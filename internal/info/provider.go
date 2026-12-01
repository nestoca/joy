package info

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/git"
	"github.com/nestoca/joy/internal/github"
	"github.com/nestoca/joy/internal/retry"
)

// ErrGitTagNotFound is returned when a release's git tag does not exist in its project repository, typically because
// the project's gitTagTemplate does not match how the repository is tagged.
var ErrGitTagNotFound = errors.New("git tag not found")

//go:generate moq -stub -out ./provider_mock.go . Provider
type Provider interface {
	GetProjectRepository(project *v1alpha1.Project) string
	GetProjectSourceDir(project *v1alpha1.Project) (string, error)
	GetCommitsMetadata(projectDir, fromTag, toTag string, subpaths []string) ([]*CommitMetadata, error)
	GetCommitsGitHubAuthors(project *v1alpha1.Project, fromTag, toTag string) (map[string]string, error)
	GetReleaseGitTag(release *v1alpha1.Release) (string, error)
	GetRelatedPullRequests(release *v1alpha1.Release) ([]*PullRequest, error)
}

type CommitMetadata struct {
	Sha     string
	Author  string
	Message string
}

type PullRequest struct {
	Number int `json:"number"`
}

type defaultProvider struct {
	gitHubOrganization    string
	defaultGitTagTemplate string
	repositoriesCacheDir  string
	joyCacheDir           string
}

func NewProvider(gitHubOrganization, defaultGitTagTemplate, repositoriesCacheDir, joyCacheDir string) Provider {
	return &defaultProvider{
		gitHubOrganization:    gitHubOrganization,
		defaultGitTagTemplate: defaultGitTagTemplate,
		repositoriesCacheDir:  repositoriesCacheDir,
		joyCacheDir:           joyCacheDir,
	}
}

func (p *defaultProvider) GetProjectRepository(proj *v1alpha1.Project) string {
	if proj.Spec.Repository != "" {
		return proj.Spec.Repository
	}
	return fmt.Sprintf("%s/%s", p.gitHubOrganization, proj.Name)
}

func (p *defaultProvider) GetProjectSourceDir(proj *v1alpha1.Project) (string, error) {
	cacheDir := cmp.Or(p.repositoriesCacheDir, filepath.Join(p.joyCacheDir, "src"))
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("creating project cache dir %q: %w", cacheDir, err)
	}

	repository := proj.Spec.Repository
	if repository == "" {
		repository = fmt.Sprintf("%s/%s", p.gitHubOrganization, proj.Name)
	}

	repoDir := filepath.Join(cacheDir, path.Base(repository))
	if _, err := os.Stat(repoDir); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		cloneOptions := github.CloneOptions{
			Repo:   repository,
			OutDir: repoDir,
		}
		if err := github.Clone(cacheDir, cloneOptions); err != nil {
			return "", fmt.Errorf("cloning project %s from repo %q: %w", proj.Name, repository, err)
		}
		return repoDir, nil
	}

	if err := git.Fetch(repoDir); err != nil {
		return "", fmt.Errorf("fetching git commits for cached project %s cloned at %q: %w", proj.Name, repoDir, err)
	}

	if err := git.FetchTags(repoDir); err != nil {
		return "", fmt.Errorf("fetching git tags for cached project %s cloned at %q: %w", proj.Name, repoDir, err)
	}
	return repoDir, nil
}

func (p *defaultProvider) GetReleaseGitTag(release *v1alpha1.Release) (string, error) {
	if release == nil {
		return "", nil
	}

	gitTagTemplate := cmp.Or(release.Project.Spec.GitTagTemplate, p.defaultGitTagTemplate)
	if gitTagTemplate == "" {
		return release.Spec.Version, nil
	}

	tmpl, err := template.New("").Parse(gitTagTemplate)
	if err != nil {
		return "", fmt.Errorf("parsing git tag template %q: %w", gitTagTemplate, err)
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, struct{ Release *v1alpha1.Release }{release}); err != nil {
		return "", fmt.Errorf("executing git tag template %q: %w", gitTagTemplate, err)
	}

	return buffer.String(), nil
}

type commitInfo struct {
	Sha   string `json:"sha"`
	Login string `json:"login"`
}

// GetCommitsMetadata returns the commits between the from and to tags, limited to those touching the given subpaths.
// When subpaths is empty, all commits between the tags are returned.
func (p *defaultProvider) GetCommitsMetadata(dir, from, to string, subpaths []string) ([]*CommitMetadata, error) {
	for _, tag := range []string{from, to} {
		if _, err := git.ResolveCommit(dir, tag); err != nil {
			return nil, retry.Abort(fmt.Errorf("%w: %s", ErrGitTagNotFound, tag))
		}
	}

	gitArgs := []string{"log", "--pretty=format:%H%n%an%n%s%n---END---%n", from + ".." + to}
	if len(subpaths) > 0 {
		gitArgs = append(gitArgs, "--")
		gitArgs = append(gitArgs, subpaths...)
	}
	cmd := exec.Command("git", gitArgs...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("executing %q: %s", "git "+strings.Join(gitArgs, " "), output)
	}

	var commits []*CommitMetadata
	commitItems := strings.SplitSeq(string(output), "\n---END---\n")
	for commitItem := range commitItems {
		commitItem = strings.TrimSpace(commitItem)
		if commitItem == "" {
			continue
		}
		lines := strings.SplitN(commitItem, "\n", 3)
		if len(lines) < 3 {
			return nil, fmt.Errorf("malformed commit output: %q", commitItem)
		}
		sha := lines[0]
		author := lines[1]
		message := lines[2]

		commits = append(commits, &CommitMetadata{
			Sha:     sha,
			Author:  author,
			Message: message,
		})
	}
	return commits, nil
}

func (p *defaultProvider) GetRelatedPullRequests(release *v1alpha1.Release) ([]*PullRequest, error) {
	output, err := github.ExecuteAndGetOutput(filepath.Dir(release.File.Path), "pr", "list", "--label", "environment:"+release.Environment.Name, "--label", "release:"+release.Name, "--json", "number")
	if err != nil {
		return nil, err
	}
	var prs []*PullRequest
	if err := json.Unmarshal([]byte(output), &prs); err != nil {
		return nil, fmt.Errorf("parsing pr list output: %w", err)
	}
	return prs, nil
}

func (p *defaultProvider) GetCommitsGitHubAuthors(project *v1alpha1.Project, fromTag, toTag string) (map[string]string, error) {
	repository := project.Spec.Repository
	if repository == "" {
		repository = fmt.Sprintf("%s/%s", p.gitHubOrganization, project.Name)
	}

	// The compare API returns at most 250 commits per page, so larger ranges must be paginated.
	ghPath := fmt.Sprintf("repos/%s/compare/%s...%s?per_page=100", repository, fromTag, toTag)
	data, err := github.ExecuteAndGetOutput(".", "api", "--paginate", "--jq", ".commits[] | {sha: .sha, login: (.author.login // .committer.login)}", ghPath)
	if err != nil {
		return nil, fmt.Errorf("getting commits GitHub authors: %w", err)
	}

	return parseCommitsGitHubAuthors(data)
}

func parseCommitsGitHubAuthors(data string) (map[string]string, error) {
	authors := make(map[string]string)
	decoder := json.NewDecoder(strings.NewReader(data))
	for decoder.More() {
		var commit commitInfo
		if err := decoder.Decode(&commit); err != nil {
			return nil, fmt.Errorf("unmarshalling commits GitHub authors: %w", err)
		}
		authors[commit.Sha] = commit.Login
	}
	return authors, nil
}

func (p *defaultProvider) GetGitTag(release *v1alpha1.Release, defaultGitTagTemplate string) (string, error) {
	gitTagTemplate := cmp.Or(release.Project.Spec.GitTagTemplate, defaultGitTagTemplate)
	if gitTagTemplate == "" {
		return release.Spec.Version, nil
	}

	tmpl, err := template.New("").Parse(gitTagTemplate)
	if err != nil {
		return "", fmt.Errorf("parsing git tag template %q: %w", gitTagTemplate, err)
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, struct{ Release *v1alpha1.Release }{release}); err != nil {
		return "", fmt.Errorf("executing git tag template %q: %w", gitTagTemplate, err)
	}

	return buffer.String(), nil
}
