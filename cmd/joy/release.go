package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/TwiN/go-color"
	"github.com/davidmdm/x/xcontainer"
	"github.com/davidmdm/x/xerr"
	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal"
	"github.com/nestoca/joy/internal/config"
	"github.com/nestoca/joy/internal/formatting"
	"github.com/nestoca/joy/internal/git"
	"github.com/nestoca/joy/internal/git/pr"
	"github.com/nestoca/joy/internal/github"
	"github.com/nestoca/joy/internal/info"
	"github.com/nestoca/joy/internal/links"
	"github.com/nestoca/joy/internal/release"
	"github.com/nestoca/joy/internal/release/filtering"
	"github.com/nestoca/joy/internal/release/list"
	"github.com/nestoca/joy/internal/release/promote"
	"github.com/nestoca/joy/internal/release/render"
	"github.com/nestoca/joy/internal/release/schema"
	"github.com/nestoca/joy/internal/release/validate"
	"github.com/nestoca/joy/internal/text"
	"github.com/nestoca/joy/internal/yml"
	"github.com/nestoca/joy/pkg/catalog"
	"github.com/nestoca/joy/pkg/helm"
)

func NewReleaseCmd(preRunConfigs PreRunConfigs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "release",
		Aliases: []string{"releases", "rel", "r"},
		Short:   "Manage releases",
		Long:    `Manage releases, such as promoting a release in a given environment.`,
		GroupID: "core",
	}
	cmd.AddCommand(NewReleaseListCmd(preRunConfigs))
	cmd.AddCommand(NewReleasePromoteCmd(PromoteParams{PreRunConfigs: preRunConfigs}))
	cmd.AddCommand(NewReleaseSelectCmd(preRunConfigs))
	cmd.AddCommand(NewReleaseRenderCmd())
	cmd.AddCommand(NewReleaseOpenCmd())
	cmd.AddCommand(NewReleaseLinksCmd())
	cmd.AddCommand(NewReleaseSchemaCmd())
	cmd.AddCommand(NewReleasePreviewCmd())
	cmd.AddCommand(NewGitCommands())
	cmd.AddCommand(NewValidateCommand())

	return cmd
}

func NewReleaseListCmd(preRunConfigs PreRunConfigs) *cobra.Command {
	var commaSeparatedEnvs, owners string
	var narrow, wide bool
	var format formatting.Format
	var onlySelection, ignoreSelection bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Args:    cobra.RangeArgs(0, 1),
		Short:   "List releases across environments",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			cat := catalog.FromContext(cmd.Context())

			shouldFilterBySelection := func() bool {
				// For table output, default is to filter by selection, unless --ignore-selection is set.
				if format == formatting.FormatTable {
					return !ignoreSelection
				}
				// For non-table output, default is to render all items, unless --only-selection is set.
				return onlySelection
			}()

			environments := func() []string {
				if commaSeparatedEnvs != "" {
					return strings.Split(commaSeparatedEnvs, ",")
				}
				if !shouldFilterBySelection {
					return nil
				}
				return cfg.Environments.Selected
			}()

			// Filter releases
			if len(args) > 0 {
				releasePattern := args[0]
				cat.WithReleaseFilter(filtering.NewNamePatternFilter(releasePattern))
			} else if len(cfg.Releases.Selected) > 0 && shouldFilterBySelection {
				cat.WithReleaseFilter(filtering.NewSpecificReleasesFilter(cfg.Releases.Selected))
			}

			// Filter releases by owners
			if owners != "" {
				cat.WithReleaseFilter(filtering.NewOwnerFilter(owners))
			}

			releaseList, err := list.GetReleaseList(cat, list.Params{
				Environments:         environments,
				ReferenceEnvironment: cfg.ReferenceEnvironment,
			})
			if err != nil {
				return fmt.Errorf("getting release list: %w", err)
			}

			return list.Render(cmd.OutOrStdout(), cat.Dir, releaseList, format, cfg.ColumnWidths.Get(narrow, wide))
		},
	}
	cmd.Flags().StringVarP(&commaSeparatedEnvs, "env", "e", "", "environments to list (comma-separated, defaults to configured selection or all)")
	cmd.Flags().StringVarP(&owners, "owners", "o", "", "List releases by owners (comma-separated, defaults to all)")
	cmd.Flags().BoolVarP(&narrow, "narrow", "n", false, "Use narrow columns mode")
	cmd.Flags().BoolVarP(&wide, "wide", "w", false, "Use wide columns mode")
	cmd.Flags().BoolVar(&onlySelection, "only-selection", false, "only render selected items (default for table output)")
	cmd.Flags().BoolVar(&ignoreSelection, "ignore-selection", false, "ignore selection and render all items (default for non-table output)")
	cmd.MarkFlagsMutuallyExclusive("narrow", "wide")
	formatting.AddFormatFlag(cmd, &format)

	preRunConfigs.PullCatalog(cmd)

	return cmd
}

type PromoteParams struct {
	Links         links.Provider
	Info          info.Provider
	Git           promote.GitProvider
	PullRequest   pr.PullRequestProvider
	Prompt        promote.PromptProvider
	Writer        yml.Writer
	PreRunConfigs PreRunConfigs
	// LoadCatalogAt checks out the catalog at given git ref and returns its config and catalog. Defaults to loadCatalogAt.
	LoadCatalogAt catalogLoaderFunc
}

func NewReleasePromoteCmd(params PromoteParams) *cobra.Command {
	var sourceEnv, targetEnv string
	var autoMerge, draft, dryRun, localOnly, noPrompt, narrow, wide bool
	var all, keepPrerelease bool
	var omit []string
	var templateVars []string
	var reviewers []string
	var updatePR string
	var updateFailedPRs bool
	var updateFailedPRsSearch string

	cmd := &cobra.Command{
		Use:     "promote [flags] [release1,release2...]",
		Aliases: []string{"prom", "p"},
		Short:   "Promote releases across environments",
		Example: `  # Interactive
  joy release promote

  # Single release
  joy release promote my-release --source staging --target production

  # Multiple releases (comma-separated, preferred)
  joy release promote release-a,release-b --source staging --target production

  # All releases
  joy release promote --all --source staging --target production

  # Update an existing promotion PR with a fresh promotion, instead of creating a new one
  joy release promote release-a,release-b --source staging --target production --update-pr 123

  # Update all promotion PRs that failed to render, inferring their releases and environments
  joy release promote --update-failed-prs

  # Update open promotion PRs matching a custom search, such as older ones without the rendering:failed label
  joy release promote --update-failed-prs --update-failed-prs-search '"No such device or address" in:body'`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if autoMerge && draft {
				return fmt.Errorf("flags --auto-merge and --draft cannot be used together")
			}
			if updateFailedPRs {
				if len(args) > 0 || all || sourceEnv != "" || targetEnv != "" {
					return fmt.Errorf("releases, --all, --source and --target are inferred from each pull request when --update-failed-prs is set")
				}
				for _, name := range []string{"reviewers", "template-var", "omit", "keep-prerelease", "auto-merge"} {
					if cmd.Flags().Changed(name) {
						return fmt.Errorf("flag --%s cannot be used with --update-failed-prs", name)
					}
				}
				return nil
			}
			if cmd.Flags().Changed("update-failed-prs-search") {
				return fmt.Errorf("flag --update-failed-prs-search requires --update-failed-prs")
			}
			if noPrompt {
				if len(args) == 0 && !all {
					return fmt.Errorf("one of releases or --all are required when no-prompt is set")
				}
				if sourceEnv == "" {
					return fmt.Errorf("source environment is required when no-prompt is set")
				}
				if targetEnv == "" {
					return fmt.Errorf("target environment is required when no-prompt is set")
				}
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, releases []string) error {
			if updateFailedPRs {
				return updateFailedPullRequests(cmd, params, updateFailedPRsSearch, dryRun)
			}

			if len(releases) > 1 {
				fmt.Fprintln(cmd.ErrOrStderr(), color.InYellow("⚠️  Warning: passing releases as space-separated arguments is deprecated, use a single comma-separated argument instead (e.g. release-a,release-b)"))
			}
			var expandedReleases []string
			for _, r := range releases {
				expandedReleases = append(expandedReleases, strings.Split(r, ",")...)
			}
			releases = expandedReleases

			cfg := config.FromContext(cmd.Context())
			cat := catalog.FromContext(cmd.Context())

			var filter filtering.Filter
			if len(releases) == 0 && !all && len(cfg.Releases.Selected) > 0 {
				// if there is no pre-selection, ie: user did not explicity pass releases nor use the --all flag
				// we want to limit the catalog releases to the user config defined release selection.
				cat.WithReleaseFilter(filtering.NewSpecificReleasesFilter(cfg.Releases.Selected))
			}

			sourceEnv, err := v1alpha1.GetEnvironmentByName(cat.Environments, sourceEnv)
			if err != nil {
				return err
			}

			targetEnv, err := v1alpha1.GetEnvironmentByName(cat.Environments, targetEnv)
			if err != nil {
				return err
			}

			templateVariables, err := parseTemplateVars(templateVars)
			if err != nil {
				return err
			}

			selectedEnvironments := v1alpha1.GetEnvironmentsByNames(cat.Environments, cfg.Environments.Selected)

			promoter := newPromotion(cmd, params, cfg, templateVariables)

			opts := promote.Opts{
				Catalog:              cat,
				SourceEnv:            sourceEnv,
				TargetEnv:            targetEnv,
				Releases:             releases,
				ReleasesFiltered:     len(releases) > 0 || filter != nil,
				NoPrompt:             noPrompt,
				AutoMerge:            autoMerge,
				All:                  all,
				Omit:                 omit,
				KeepPrerelease:       keepPrerelease,
				Draft:                draft,
				SelectedEnvironments: selectedEnvironments,
				DryRun:               dryRun,
				LocalOnly:            localOnly,
				MaxColumnWidth:       cfg.ColumnWidths.Get(narrow, wide),
				Reviewers:            reviewers,
				UpdatePullRequest:    updatePR,
			}

			_, err = promoter.Promote(opts)
			return err
		},
	}

	cmd.Flags().StringVarP(&sourceEnv, "source", "s", "", "Source environment (interactive if not specified)")
	cmd.Flags().StringVarP(&targetEnv, "target", "t", "", "Target environment (interactive if not specified)")
	cmd.Flags().BoolVar(&autoMerge, "auto-merge", false, "Add auto-merge label to release PR")
	cmd.Flags().BoolVar(&draft, "draft", false, "Create draft release PR")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Dry run (do not create PR)")
	cmd.Flags().BoolVar(&localOnly, "local-only", false, "Similar to dry-run, but updates the release file(s) on the local filesystem only. There is no branch, commits, or PR created.")
	cmd.Flags().BoolVar(&noPrompt, "no-prompt", false, "Do not prompt user for anything")
	cmd.Flags().StringSliceVar(&templateVars, "template-var", nil, "Variable to pass to PR/commit templates, in the form of key=value (flag can be specified multiple times)")
	cmd.Flags().BoolVarP(&narrow, "narrow", "n", false, "Use narrow columns mode")
	cmd.Flags().BoolVarP(&wide, "wide", "w", false, "Use wide columns mode")
	cmd.Flags().BoolVar(&all, "all", false, "Select all releases")
	cmd.Flags().BoolVar(&keepPrerelease, "keep-prerelease", false, "Do not promote releases that are prereleases in target env")
	cmd.Flags().StringSliceVar(&omit, "omit", nil, "Releases to omit from promotion")
	cmd.Flags().StringSliceVar(&reviewers, "reviewers", nil, "Additional reviewers to add to the PR (can be specified multiple times)")
	cmd.Flags().StringVar(&updatePR, "update-pr", "", "Number, URL or branch of an existing promotion PR to update instead of creating a new one (its title, body, labels and reviewers are re-rendered, and its branch is force pushed when open)")
	cmd.MarkFlagsMutuallyExclusive("narrow", "wide")
	cmd.Flags().BoolVar(&updateFailedPRs, "update-failed-prs", false, "Update promotion PRs matching --update-failed-prs-search, except open and approved ones, as with --update-pr, inferring their releases, environments and triggering author from their labels, branch and body")
	cmd.Flags().StringVar(&updateFailedPRsSearch, "update-failed-prs-search", fmt.Sprintf("label:%q", promote.RenderingFailedLabel), "GitHub search query selecting the PRs to update with --update-failed-prs")
	cmd.MarkFlagsMutuallyExclusive("update-pr", "draft")
	cmd.MarkFlagsMutuallyExclusive("update-pr", "local-only")
	cmd.MarkFlagsMutuallyExclusive("update-pr", "update-failed-prs")
	cmd.MarkFlagsMutuallyExclusive("update-failed-prs", "draft")
	cmd.MarkFlagsMutuallyExclusive("update-failed-prs", "local-only")

	params.PreRunConfigs.PullCatalog(cmd)

	return cmd
}

// newPromotion returns the promotion configured from given joy config, using given params providers when set.
func newPromotion(cmd *cobra.Command, params PromoteParams, cfg *config.Config, templateVariables map[string]string) *promote.Promotion {
	infoProvider := info.NewProvider(cfg.GitHubOrganization, cfg.Templates.Project.GitTag, cfg.RepositoriesDir, cfg.JoyCache)

	return &promote.Promotion{
		CommitTemplate:      cfg.Templates.Release.Promote.Commit,
		PullRequestTemplate: cfg.Templates.Release.Promote.PullRequest,
		TemplateVariables:   templateVariables,
		PromptProvider:      cmp.Or[promote.PromptProvider](params.Prompt, promote.NewInteractivePromptProvider(cmd.OutOrStdout())),
		GitProvider:         cmp.Or[promote.GitProvider](params.Git, promote.NewShellGitProvider(cfg.CatalogDir, config.CatalogRefFromContext(cmd.Context()))),
		PullRequestProvider: cmp.Or[pr.PullRequestProvider](params.PullRequest, github.NewPullRequestProvider(cfg.CatalogDir)),
		YamlWriter:          cmp.Or[yml.Writer](params.Writer, yml.DiskWriter),
		InfoProvider:        cmp.Or(params.Info, infoProvider),
		LinksProvider:       cmp.Or(params.Links, links.NewProvider(infoProvider, cfg.Templates)),
		Out:                 cmd.OutOrStdout(),
	}
}

func parseTemplateVars(templateVars []string) (map[string]string, error) {
	vars := make(map[string]string)
	for _, templateVar := range templateVars {
		key, value, ok := strings.Cut(templateVar, "=")
		if !ok {
			return nil, fmt.Errorf("malformed template variable (expecting 'key=value' pair): %q", templateVar)
		}
		vars[key] = value
	}
	return vars, nil
}

func NewReleaseSelectCmd(preRunConfigs PreRunConfigs) *cobra.Command {
	allFlag := false
	cmd := &cobra.Command{
		Use:     "select",
		Aliases: []string{"sel"},
		Short:   "Select releases to include in listings and promotions",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			cat := catalog.FromContext(cmd.Context())
			return release.ConfigureSelection(cat, cfg.FilePath, allFlag)
		},
	}
	cmd.Flags().BoolVarP(&allFlag, "all", "a", false, "Select all releases (non-interactive)")

	preRunConfigs.PullCatalog(cmd)

	return cmd
}

func NewReleaseRenderCmd() *cobra.Command {
	var (
		all          bool
		allEnvs      bool
		environments []string
		colorEnabled bool
		gitRef       string
		diffRef      string
		diffContext  int
		verbose      bool
		valuesOnly   bool
		normalize    bool
		debug        bool
		useRawYaml   bool
		labels       = map[string]string{}
	)

	cmd := &cobra.Command{
		Use:   "render [release]",
		Short: "render kubernetes manifests from joy release",
		RunE: func(cmd *cobra.Command, releases []string) (err error) {
			cfg := config.FromContext(cmd.Context())

			uniq := func(values []string) []string {
				seen := map[string]struct{}{}
				result := []string{}
				for _, value := range values {
					if value == "" {
						continue
					}
					if _, ok := seen[value]; ok {
						continue
					}
					seen[value] = struct{}{}
					result = append(result, value)
				}
				slices.Sort(result)
				return result
			}

			setupWorktree := func(name, ref string) (path string, restore func() error, err error) {
				if ref == "" {
					return cfg.CatalogDir, func() error { return nil }, nil
				}
				sha, err := git.RevParse(cfg.CatalogDir, ref)
				if err != nil {
					return "", nil, fmt.Errorf("cannot rev-parse: %w", err)
				}
				worktree, err := git.CreateWorktree(cfg.CatalogDir, name, sha)
				if err != nil {
					return "", nil, err
				}
				return worktree, func() error { return git.RemoveWorktree(cfg.CatalogDir, worktree) }, nil
			}

			diffTree, teardown, err := setupWorktree("diffRef", diffRef)
			if err != nil {
				return fmt.Errorf("setting up worktree for diff: %w", err)
			}
			defer func(teardown func() error) { err = xerr.Join(err, teardown()) }(teardown)

			gitTree, teardown, err := setupWorktree("gitRef", gitRef)
			if err != nil {
				return fmt.Errorf("setting up worktree for ref: %w", err)
			}
			defer func(teardown func() error) { err = xerr.Join(err, teardown()) }(teardown)

			trees := uniq([]string{diffTree, gitTree})

			knownEnvironments, err := func() (envs []string, err error) {
				for _, path := range trees {
					// In this case we cannot use the config or catalog loaded from the context
					// Since we need to reload at whatever git reference we are at.
					cfg, err := config.Load(cmd.Context(), "", path)
					if err != nil {
						return nil, fmt.Errorf("loading config: %w", err)
					}
					cat, err := catalog.Load(cmd.Context(), path, cfg.KnownChartRefs())
					if err != nil {
						return nil, fmt.Errorf("loading catalog: %w", err)
					}
					envs = append(envs, cat.GetEnvironmentNames()...)
				}
				return uniq(envs), nil
			}()
			if err != nil {
				return fmt.Errorf("getting known environments: %w", err)
			}

			if !allEnvs && len(environments) == 0 {
				environments, err = internal.MultiSelect("Which environment(s) do you want to render from?", knownEnvironments)
				if err != nil {
					return
				}
			}
			if allEnvs {
				environments = nil
			}

			var errs []error
			for _, env := range environments {
				if !slices.Contains(knownEnvironments, env) {
					errs = append(errs, fmt.Errorf("%s", env))
				}
			}

			if err := xerr.MultiErrOrderedFrom("unknown environment(s)", errs...); err != nil {
				return err
			}

			knownReleases, err := func() (releases []string, err error) {
				for _, path := range trees {
					// In this case we cannot use the config or catalog loaded from the context
					// Since we need to reload at whatever git reference we are at.
					cfg, err := config.Load(cmd.Context(), "", path)
					if err != nil {
						return nil, fmt.Errorf("loading config: %w", err)
					}
					cat, err := catalog.Load(cmd.Context(), path, cfg.KnownChartRefs())
					if err != nil {
						return nil, fmt.Errorf("loading catalog: %w", err)
					}
					cat.WithEnvironments(environments)
					releases = append(releases, cat.GetReleaseNames()...)
				}
				return uniq(releases), nil
			}()
			if err != nil {
				return fmt.Errorf("getting known releases: %w", err)
			}

			if !all && len(releases) == 0 {
				releases, err = internal.MultiSelect("Which release(s) do you want to render?", knownReleases)
				if err != nil {
					return
				}
			}
			if all {
				releases = nil
			}

			for _, releaseItem := range releases {
				if !slices.Contains(knownReleases, releaseItem) {
					errs = append(errs, fmt.Errorf("%s", releaseItem))
				}
			}

			if err := xerr.MultiErrOrderedFrom("unknown release(s)", errs...); err != nil {
				return err
			}

			render := func(path string) (result map[string]string, err error) {
				// In this case we cannot use the config or catalog loaded from the context
				// Since we need to reload at whatever git reference we are at.
				cfg, err := config.Load(cmd.Context(), "", path)
				if err != nil {
					return nil, fmt.Errorf("loading config: %w", err)
				}

				cat, err := catalog.Load(cmd.Context(), path, cfg.KnownChartRefs())
				if err != nil {
					return nil, fmt.Errorf("loading catalog (%s): %w", path, err)
				}

				overlays, err := cat.Overlays.Match(labels)
				if err != nil {
					return nil, fmt.Errorf("matching overlays against labels: %w", err)
				}

				cat.WithEnvironments(environments)
				cat.WithReleases(releases)

				cache := helm.ChartCache{
					Refs:            cfg.Charts,
					DefaultChartRef: cfg.DefaultChartRef,
					Root:            cfg.JoyCache,
					Puller:          helm.CLI{IO: internal.IoFromCommand(cmd)},
				}

				results := map[string]string{}

				for i := range cat.Releases.Environments {
					for _, cross := range cat.Releases.Items {
						releaseItem := cross.Releases[i]
						if releaseItem == nil {
							continue
						}

						releaseIdentifier := releaseItem.Environment.Name + "/" + releaseItem.Name

						chart, err := cache.GetReleaseChartFS(cmd.Context(), releaseItem)
						if err != nil {
							return nil, fmt.Errorf("getting chart for release: %s: %w", releaseIdentifier, err)
						}

						params := render.RenderParams{
							Release:    releaseItem,
							Overlays:   overlays,
							Chart:      chart,
							Helm:       helm.CLI{IO: internal.IoFromCommand(cmd), Debug: debug},
							ValuesOnly: valuesOnly,
							UseRawYaml: useRawYaml,
						}

						result, err := render.Render(cmd.Context(), params)
						if err != nil {
							return nil, fmt.Errorf("rendering release: %s: %w", releaseIdentifier, err)
						}

						if normalize {
							var (
								builder strings.Builder
								encoder = yaml.NewEncoder(&builder)
								decoder = yaml.NewDecoder(strings.NewReader(result))
							)
							for {
								var elem any
								if err := decoder.Decode(&elem); err != nil {
									if errors.Is(err, io.EOF) {
										break
									}
									return nil, fmt.Errorf("failed to decode values for release: %s: %w", releaseIdentifier, err)
								}
								if err := encoder.Encode(elem); err != nil {
									return nil, fmt.Errorf("failed to encode values for release: %s: %w", releaseIdentifier, err)
								}
							}
							result = builder.String()
						}

						results[releaseIdentifier] = result
					}
				}

				return results, nil
			}

			orderedKeys := func(items ...map[string]string) []string {
				set := make(xcontainer.Set[string])
				for _, m := range items {
					set = set.Union(xcontainer.SetFrom(maps.Keys(m)))
				}
				return slices.Sorted(set.All())
			}

			header := func(name string) string {
				value := fmt.Sprintf("===\n%s\n===", name)
				if colorEnabled {
					value = color.InBold(color.InCyan(value))
				}
				return value
			}

			content := func(value string) string {
				if !colorEnabled {
					return value
				}
				lines := strings.Split(value, "\n")
				for i, line := range lines {
					if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "# Source:") {
						lines[i] = color.InYellow(line)
					}
				}
				return strings.Join(lines, "\n")
			}

			gitRefResult, err := render(gitTree)
			if err != nil {
				return err
			}

			if diffRef == "" {
				for _, key := range orderedKeys(gitRefResult) {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s\n%s\n\n", header(key), content(gitRefResult[key]))
				}
				return nil
			}

			diffRefResult, err := render(diffTree)
			if err != nil {
				return err
			}

			diffFunc := func() text.DiffFunc {
				if colorEnabled {
					return text.DiffColorized
				}
				return text.Diff
			}()

			for _, key := range orderedKeys(gitRefResult, diffRefResult) {
				diff := diffFunc(
					text.File{Name: cmp.Or(gitRef, "(current)"), Content: content(gitRefResult[key])},
					text.File{Name: diffRef, Content: content(diffRefResult[key])},
					diffContext,
				)
				if !verbose && diff == "" {
					continue
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s\n%s\n\n", header(key), diff)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&gitRef, "git-ref", "", "git ref to checkout before render")
	cmd.Flags().StringVar(&diffRef, "diff-ref", "", "git ref to checkout before render")
	cmd.Flags().IntVarP(&diffContext, "diff-context", "c", 4, "line context when rendering diff")

	cmd.Flags().StringSliceVarP(&environments, "env", "e", nil, "environments to select releases from.")
	cmd.Flags().BoolVar(&colorEnabled, "color", term.IsTerminal(int(os.Stdout.Fd())), "toggle output with color")
	cmd.Flags().BoolVar(&all, "all", false, "select all releases to be rendered")
	cmd.Flags().BoolVar(&allEnvs, "all-envs", false, "select all environments to render from")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "print empty diffs with headers")
	cmd.Flags().BoolVar(&valuesOnly, "values", false, "print rendered chart values only")
	cmd.Flags().BoolVar(&debug, "debug", false, "send the --debug flag to the helm cli")
	cmd.Flags().BoolVar(&normalize, "normalize", false, "decodes and re-encodes the rendered yaml into a normalized format so that templating diffs are ignored")
	cmd.Flags().BoolVar(&useRawYaml, "raw-yaml", false, "use raw release yaml instead of joy parsed releases for rendering")
	cmd.Flags().Func("label", "labels to be evaluated against catalog overlays", func(text string) error {
		k, v, ok := strings.Cut(text, "=")
		if !ok {
			return fmt.Errorf("label must be of format key=value but got: %s", text)
		}
		labels[k] = v
		return nil
	})

	return cmd
}

func NewValidateCommand() *cobra.Command {
	var env string
	var noRender bool
	var noValueTags bool
	var useRawYaml bool

	cmd := &cobra.Command{
		Use:   "validate [releases...]",
		Short: "validate releases",
		Args:  cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())

			selectedEnvs := func() []string {
				if env == "" {
					return cfg.Environments.Selected
				}
				return strings.Split(env, ",")
			}()

			releaseFilter := func() filtering.Filter {
				if len(args) == 0 {
					return nil
				}
				return filtering.NewSpecificReleasesFilter(args)
			}()

			cat := catalog.FromContext(cmd.Context())
			cat.WithEnvironments(selectedEnvs)
			cat.WithReleaseFilter(releaseFilter)

			var releases []*v1alpha1.Release
			for _, item := range cat.Releases.Items {
				for _, rel := range item.Releases {
					if rel == nil {
						continue
					}
					releases = append(releases, rel)
				}
			}

			return validate.Validate(cmd.Context(), validate.ValidateParams{
				Releases:    releases,
				NoRender:    noRender,
				NoValueTags: noValueTags,
				UseRawYaml:  useRawYaml,
				Helm:        helm.CLI{IO: internal.IO{Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), In: cmd.InOrStdin()}},
				ChartCache: helm.ChartCache{
					Refs:            cfg.Charts,
					DefaultChartRef: cfg.DefaultChartRef,
					Root:            cfg.JoyCache,
					Puller:          helm.CLI{IO: internal.IO{Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), In: cmd.InOrStdin()}},
				},
			})
		},
	}

	cmd.Flags().StringVarP(&env, "env", "e", "", "environment to select release from.")
	cmd.Flags().BoolVarP(&noRender, "no-render", "", false, "skips release rendering validation step")
	cmd.Flags().BoolVarP(&noValueTags, "no-value-tags", "", false, "disallows tags on mapping values")
	cmd.Flags().BoolVarP(&useRawYaml, "raw-yaml", "", false, "validate against raw yaml release instead of joy parsed release")

	return cmd
}

func NewGitCommands() *cobra.Command {
	buildCommand := func(command string) *cobra.Command {
		var (
			source string
			target string
		)
		cmd := &cobra.Command{
			Use:     command + " <release>",
			Aliases: []string{command[0:1]},
			Args:    cobra.MinimumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg := config.FromContext(cmd.Context())
				cat := catalog.FromContext(cmd.Context())

				if target == "" {
					target = cfg.ReferenceEnvironment
				}

				if target == "" {
					return fmt.Errorf("unable to determine target environment: specify target or set your reference environment in your config")
				}

				releaseName := args[0]

				var sourceRelease, targetRelease *v1alpha1.Release

				for _, cross := range cat.Releases.Items {
					if cross.Name != releaseName {
						continue
					}
					for _, rel := range cross.Releases {
						if rel == nil {
							continue
						}
						switch rel.Environment.Name {
						case source:
							sourceRelease = rel
						case target:
							targetRelease = rel
						}
					}
					break
				}

				if sourceRelease == nil {
					return fmt.Errorf("no source release found")
				}
				if targetRelease == nil {
					return fmt.Errorf("no target release found")
				}

				infoProvider := info.NewProvider(cfg.GitHubOrganization, cfg.Templates.Project.GitTag, cfg.RepositoriesDir, cfg.JoyCache)
				repoDir, err := infoProvider.GetProjectSourceDir(sourceRelease.Project)
				if err != nil {
					return fmt.Errorf("cloning repository: %w", err)
				}

				sourceTag, err := infoProvider.GetReleaseGitTag(sourceRelease)
				if err != nil {
					return fmt.Errorf("getting tag for source version %s of release %s: %w", sourceRelease.Spec.Version, sourceRelease.Name, err)
				}

				targetTag, err := infoProvider.GetReleaseGitTag(targetRelease)
				if err != nil {
					return fmt.Errorf("getting tag for target version %s of release %s: %w", targetRelease.Spec.Version, targetRelease.Name, err)
				}

				gitArgs := append([]string{command}, args[1:]...)
				gitArgs = append(gitArgs, sourceTag+".."+targetTag)

				if sourceRelease.Project.Spec.RepositorySubpaths != nil {
					if !slices.Contains(gitArgs, "--") {
						gitArgs = append(gitArgs, "--")
					}
					gitArgs = append(gitArgs, sourceRelease.Project.Spec.RepositorySubpaths...)
				}

				fmt.Println(color.InCyan("running:"), color.InBold("git "+strings.Join(gitArgs, " ")), color.InCyan("in"), color.InBold(repoDir))
				fmt.Println()

				gitCommand := exec.Command("git", gitArgs...)
				gitCommand.Dir = repoDir
				gitCommand.Stdout = os.Stdout
				gitCommand.Stderr = os.Stderr
				gitCommand.Stdin = os.Stdin
				gitCommand.Env = os.Environ()

				return gitCommand.Run()
			},
		}

		cmd.Flags().StringVar(&source, "source", "", "source environment to compare release from")
		cmd.Flags().StringVar(&target, "target", "", "target environment to compare release to")

		if err := cmd.MarkFlagRequired("source"); err != nil {
			panic(err)
		}

		return cmd
	}

	root := &cobra.Command{
		Use:     "git",
		Aliases: []string{"g"},
		Short:   "apply git commands to releases between environments",
	}

	root.AddCommand(buildCommand("diff"))
	root.AddCommand(buildCommand("log"))

	return root
}

func NewReleaseOpenCmd() *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:     "open [flags] [release] [link]",
		Aliases: []string{"open", "o"},
		Short:   "Open release link",
		Args:    cobra.RangeArgs(0, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			cat := catalog.FromContext(cmd.Context())

			releaseName := ""
			if len(args) >= 1 {
				releaseName = args[0]
			}

			linkName := ""
			if len(args) >= 2 {
				linkName = args[1]
			}

			var filter filtering.Filter
			if releaseName == "" && len(cfg.Releases.Selected) > 0 {
				filter = filtering.NewSpecificReleasesFilter(cfg.Releases.Selected)
			}

			cat.WithReleaseFilter(filter)

			infoProvider := info.NewProvider(cfg.GitHubOrganization, cfg.Templates.Project.GitTag, cfg.RepositoriesDir, cfg.JoyCache)
			linksProvider := links.NewProvider(infoProvider, cfg.Templates)

			releaseLinks, err := links.GetReleaseLinks(linksProvider, cat, env, releaseName)
			if err != nil {
				return fmt.Errorf("getting release links: %w", err)
			}

			url, err := links.GetOrSelectLinkUrl(releaseLinks, linkName)
			if err != nil {
				return err
			}

			return browser.OpenURL(url)
		},
	}

	cmd.Flags().StringVarP(&env, "env", "e", "", "Environment (interactive if not specified)")

	return cmd
}

func NewReleaseLinksCmd() *cobra.Command {
	var env string

	cmd := &cobra.Command{
		Use:     "links [flags] [release] [link]",
		Aliases: []string{"links", "link", "lnk"},
		Short:   "List release links",
		Args:    cobra.RangeArgs(0, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.FromContext(cmd.Context())
			cat := catalog.FromContext(cmd.Context())

			releaseName := ""
			if len(args) >= 1 {
				releaseName = args[0]
			}

			linkName := ""
			if len(args) >= 2 {
				linkName = args[1]
			}

			var filter filtering.Filter
			if releaseName == "" && len(cfg.Releases.Selected) > 0 {
				filter = filtering.NewSpecificReleasesFilter(cfg.Releases.Selected)
			}

			cat.WithReleaseFilter(filter)

			infoProvider := info.NewProvider(cfg.GitHubOrganization, cfg.Templates.Project.GitTag, cfg.RepositoriesDir, cfg.JoyCache)
			linksProvider := links.NewProvider(infoProvider, cfg.Templates)

			releaseLinks, err := links.GetReleaseLinks(linksProvider, cat, env, releaseName)
			if err != nil {
				return fmt.Errorf("getting release links: %w", err)
			}

			output, err := links.FormatLinks(releaseLinks, linkName)
			if err != nil {
				return fmt.Errorf("formatting links: %w", err)
			}

			_, err = fmt.Fprint(cmd.OutOrStdout(), output)
			return err
		},
	}

	cmd.Flags().StringVarP(&env, "env", "e", "", "Environment (interactive if not specified)")

	return cmd
}

func NewReleaseSchemaCmd() *cobra.Command {
	var (
		env         string
		interactive bool
	)
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Show the Release CRD or chart #values schema",
		Long: `Show the schema for a release's chart values, or the Release CRD when no release is given.

With -i/--interactive, browse the schema in a terminal tree UI (requires a TTY).`,
		Args: cobra.RangeArgs(0, 1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 && env == "" {
				return fmt.Errorf("environment (--env flag) is required when querying a release")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if interactive && !term.IsTerminal(int(os.Stdout.Fd())) {
				return fmt.Errorf("interactive schema browser requires a terminal (stdout is not a TTY)")
			}

			if len(args) == 0 {
				return showSchema(cmd, interactive, v1alpha1.ReleaseSchema(), "#release", v1alpha1.ReleaseSpecification())
			}

			cat := catalog.FromContext(cmd.Context())

			foundRelease, err := cat.LookupRelease(env, args[0])
			if err != nil {
				return fmt.Errorf("looking up release: %w", err)
			}

			cfg := config.FromContext(cmd.Context())

			charts := helm.ChartCache{
				Refs:            cfg.Charts,
				DefaultChartRef: cfg.DefaultChartRef,
				Root:            cfg.JoyCache,
				Puller:          helm.CLI{IO: internal.IO{Out: cmd.ErrOrStderr(), Err: cmd.ErrOrStderr()}},
			}

			chart, err := charts.GetReleaseChartFS(cmd.Context(), foundRelease)
			if err != nil {
				return fmt.Errorf("getting release chart: %w", err)
			}

			schemaBytes, err := chart.ReadFile("values.cue")
			if err != nil {
				if os.IsNotExist(err) {
					return showSchema(cmd, interactive, v1alpha1.ReleaseSchema(), "#release", v1alpha1.ReleaseSpecification())
				}
				return fmt.Errorf("reading schema: %w", err)
			}

			valuesSchema := cuecontext.New().CompileBytes(schemaBytes).LookupPath(cue.MakePath(cue.Def("values")))
			return showSchema(cmd, interactive, valuesSchema, "#values", internal.StringifySchema(valuesSchema))
		},
	}

	cmd.Flags().StringVar(&env, "env", "", "environment to find release from")
	cmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "browse schema in an interactive terminal UI")
	return cmd
}

func showSchema(cmd *cobra.Command, interactive bool, value cue.Value, rootName, printed string) error {
	if interactive {
		tree, err := schema.BuildTree(value, rootName)
		if err != nil {
			return err
		}
		return schema.RunBrowser(internal.IoFromCommand(cmd), tree)
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), printed)
	return err
}
