package promote

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"text/template"
	"unicode"

	"github.com/Masterminds/sprig/v3"
	"golang.org/x/mod/semver"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/github"
	"github.com/nestoca/joy/internal/info"
	"github.com/nestoca/joy/internal/release/cross"
	"github.com/nestoca/joy/internal/retry"
)

type ChangeType string

const (
	ChangeTypeUpgrade   ChangeType = "Upgrade"
	ChangeTypeDowngrade ChangeType = "Downgrade"
	ChangeTypeUpdate    ChangeType = "Update"
)

type ReleaseInfo struct {
	Name                string
	Project             *v1alpha1.Project
	Reviewers           []string
	Repository          string
	Source              EnvironmentReleaseInfo
	Target              EnvironmentReleaseInfo
	OlderGitTag         string
	NewerGitTag         string
	IsPrerelease        bool
	ValuesChanged       bool
	ChangeType          ChangeType
	Commits             []*CommitInfo
	RelatedPullRequests []*info.PullRequest
	Error               error
}

type EnvironmentReleaseInfo struct {
	*v1alpha1.Release
	DisplayVersion string
	GitTag         string
	Links          map[string]string
}

type PromotionInfo struct {
	SourceEnvironment *v1alpha1.Environment
	TargetEnvironment *v1alpha1.Environment
	Releases          []*ReleaseInfo
	Variables         map[string]string
	Error             error
}

// isRenderingFailed reports whether any release failed to render for a reason that updating the pull request later may
// fix, as opposed to misconfigurations such as a gitTagTemplate not matching the repository tags, which are only
// reported in the message.
func (p *PromotionInfo) isRenderingFailed() bool {
	for _, release := range p.Releases {
		if release.Error != nil && !errors.Is(release.Error, info.ErrGitTagNotFound) {
			return true
		}
	}
	return false
}

type CommitInfo struct {
	Sha          string
	ShortSha     string
	Author       string
	GitHubAuthor string
	Message      string
	ShortMessage string
}

func getReleaseInfo(cross *cross.Release, sourceRelease, targetRelease *v1alpha1.Release, opts PerformOpts) (*ReleaseInfo, error) {
	project := sourceRelease.Project
	changeType := ChangeTypeUpgrade
	if targetRelease != nil {
		comparison := semver.Compare("v"+sourceRelease.Spec.Version, "v"+targetRelease.Spec.Version)
		if comparison < 0 {
			changeType = ChangeTypeDowngrade
		} else if comparison > 0 {
			changeType = ChangeTypeUpgrade
		} else {
			changeType = ChangeTypeUpdate
		}
	}

	displayTargetVersion := "(undefined)"
	if targetRelease != nil {
		displayTargetVersion = targetRelease.Spec.Version
	}

	sourceTag, err := opts.infoProvider.GetReleaseGitTag(sourceRelease)
	if err != nil {
		return nil, fmt.Errorf("getting tag for source version %s of release %s: %w", sourceRelease.Spec.Version, sourceRelease.Name, err)
	}

	targetTag := sourceTag
	if targetRelease != nil {
		targetTag, err = opts.infoProvider.GetReleaseGitTag(targetRelease)
		if err != nil {
			return nil, fmt.Errorf("getting tag for target version %s of release %s: %w", targetRelease.Spec.Version, targetRelease.Name, err)
		}
	}

	olderTag := targetTag
	newerTag := sourceTag
	if changeType == ChangeTypeDowngrade {
		olderTag = sourceTag
		newerTag = targetTag
	}

	sourceLinks, err := opts.linksProvider.GetReleaseLinks(sourceRelease)
	if err != nil {
		return nil, fmt.Errorf("getting source release links: %w", err)
	}
	targetLinks, err := opts.linksProvider.GetReleaseLinks(targetRelease)
	if err != nil {
		return nil, fmt.Errorf("getting target release links: %w", err)
	}

	repository := opts.infoProvider.GetProjectRepository(project)
	releaseInfo := ReleaseInfo{
		Name:          sourceRelease.Name,
		Project:       project,
		Reviewers:     []string{},
		Repository:    repository,
		Source:        EnvironmentReleaseInfo{Release: sourceRelease, DisplayVersion: sourceRelease.Spec.Version, GitTag: sourceTag, Links: sourceLinks},
		Target:        EnvironmentReleaseInfo{Release: targetRelease, DisplayVersion: displayTargetVersion, GitTag: targetTag, Links: targetLinks},
		OlderGitTag:   olderTag,
		NewerGitTag:   newerTag,
		IsPrerelease:  IsPrerelease(sourceRelease) || IsPrerelease(targetRelease),
		ValuesChanged: cross.PromotedFile != nil && !cross.ValuesInSync,
		ChangeType:    changeType,
		Commits:       []*CommitInfo{},
		Error:         nil,
	}

	if releaseInfo.IsPrerelease {
		return &releaseInfo, nil
	}

	projectDir, err := retry.Retriable(func() (string, error) {
		return opts.infoProvider.GetProjectSourceDir(project)
	})
	if errors.Is(err, github.ErrRepositoryNotFound) {
		fmt.Printf("⚠️ Repository %s not found: skipping its commits\n", repository)
		releaseInfo.Reviewers = project.Spec.Reviewers
		return &releaseInfo, nil
	}
	if err != nil {
		// We still want to continue if there is failure
		fmt.Printf("⚠️ Failed to clone %s repository attempts: %v\n", repository, err)
		releaseInfo.Error = fmt.Errorf("getting project source dir: %w", err)
		return &releaseInfo, nil
	}

	commitsMetadata, err := opts.infoProvider.GetCommitsMetadata(projectDir, olderTag, newerTag, project.Spec.RepositorySubpaths)
	if errors.Is(err, info.ErrGitTagNotFound) {
		hint := fmt.Sprintf("check that gitTagTemplate of project %s matches the tags of repository %s", project.Name, repository)
		if project.File != nil {
			hint += fmt.Sprintf(" (%s)", project.File.Path)
		}
		fmt.Printf("⚠️ %v: %s\n", err, hint)
		releaseInfo.Error = fmt.Errorf("getting commits metadata: %w: %s", err, hint)
		return &releaseInfo, nil
	}
	if err != nil {
		releaseInfo.Error = fmt.Errorf("getting commits metadata: %w", err)
		return &releaseInfo, nil
	}

	gitHubAuthors, err := opts.infoProvider.GetCommitsGitHubAuthors(project, olderTag, newerTag)
	if err != nil {
		releaseInfo.Error = fmt.Errorf("getting GitHub authors: %w", err)
		gitHubAuthors = nil
	}

	releaseInfo.Reviewers = project.Spec.Reviewers

	for _, metadata := range commitsMetadata {
		metadata.Message, err = injectPullRequestLinks(repository, metadata.Message)
		if err != nil {
			return nil, fmt.Errorf("injecting pull request links: %w", err)
		}

		shortMessage, _, _ := strings.Cut(metadata.Message, "\n")
		releaseInfo.Commits = append(releaseInfo.Commits, &CommitInfo{
			Sha:          metadata.Sha,
			ShortSha:     metadata.Sha[:min(7, len(metadata.Sha))],
			Author:       metadata.Author,
			GitHubAuthor: gitHubAuthors[metadata.Sha],
			Message:      metadata.Message,
			ShortMessage: shortMessage,
		})
	}

	if targetRelease != nil {
		releaseInfo.RelatedPullRequests, err = opts.infoProvider.GetRelatedPullRequests(targetRelease)
		if err != nil {
			return nil, fmt.Errorf("listing related pull requests for release %s: %w", sourceRelease.Name, err)
		}
	}
	return &releaseInfo, nil
}

func IsPrerelease(release *v1alpha1.Release) bool {
	if release == nil {
		return false
	}
	version := release.Spec.Version
	return semver.Prerelease("v"+version) != "" || semver.Build("v"+version) != ""
}

func renderMessage(messageTemplate string, info *PromotionInfo) (string, error) {
	getErrorMessage := func(err error) string {
		return fmt.Sprintf("Promote %d releases (%s -> %s)\n\nFailed to render message: %v",
			len(info.Releases), info.SourceEnvironment.Name,
			info.TargetEnvironment.Name, err)
	}

	tmpl, err := template.New("message").Funcs(sprig.FuncMap()).Parse(messageTemplate)
	if err != nil {
		return getErrorMessage(fmt.Errorf("parsing message template: %w", err)), nil
	}

	var message strings.Builder
	if err := tmpl.Execute(&message, info); err != nil {
		return getErrorMessage(fmt.Errorf("executing message template: %w", err)), nil
	}

	if info.Error != nil {
		// Errors go right after the title, so that they survive the truncation of long pull request bodies.
		title, body, _ := strings.Cut(message.String(), "\n")
		return fmt.Sprintf("%s\n\n# Rendering Errors: %v\n%s", title, info.Error, body), nil
	}

	return message.String(), nil
}

// pullRequestReferenceRegex matches #N at the start of a line, or after whitespace or an opening parenthesis or
// separator, like squash merge titles "fix: something (#123)". It leaves alone references that are already links
// "[#123](...)", that name another repository "owner/repo#123", URL fragments "https://host/path#123", and
// entities "&#123;". RE2 has no lookbehind, so the preceding character is captured and kept.
var pullRequestReferenceRegex = regexp.MustCompile(`(?m)(^|[\s(,;:])#(\d+)\b`)

func injectPullRequestLinks(repo string, text string) (string, error) {
	// Iterate over the matches in reverse order, to prevent replacement from offsetting indexes
	matches := pullRequestReferenceRegex.FindAllStringSubmatchIndex(text, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		match := matches[i]
		if isInURL(text, match[4]-1) {
			continue
		}
		prefix := text[match[2]:match[3]]
		prNumber := text[match[4]:match[5]]
		replacement := fmt.Sprintf("[#%s](https://github.com/%s/pull/%s)", prNumber, repo, prNumber)
		text = text[:match[0]] + prefix + replacement + text[match[1]:]
	}

	return text, nil
}

// isInURL reports whether the "#" at hashIndex belongs to a URL, like the fragment of "https://host/path:#12",
// by looking for a scheme in the word it is part of. A word ends at whitespace, and at the ")" or ">" closing a
// Markdown link "[docs](https://host)" or an autolink "<https://host>", so "[docs](https://host),#12" still links.
func isInURL(text string, hashIndex int) bool {
	wordStart := strings.LastIndexFunc(text[:hashIndex], func(r rune) bool {
		return unicode.IsSpace(r) || r == ')' || r == '>'
	}) + 1
	return strings.Contains(text[wordStart:hashIndex], "://")
}
