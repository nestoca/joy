package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/davidmdm/x/xcontainer"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
	sigsyaml "sigs.k8s.io/yaml"

	"github.com/nestoca/survey/v2"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/environment"
	"github.com/nestoca/joy/internal/k8s"
	"github.com/nestoca/joy/internal/shell"
	"github.com/nestoca/joy/internal/style"
	"github.com/nestoca/joy/pkg/catalog"
)

func NewClusterCmd() *cobra.Command {
	var (
		envName string
		env     *v1alpha1.Environment
		cluster k8s.ClusterDefinition
	)

	cmd := &cobra.Command{
		Use:  "cluster",
		Args: cobra.ArbitraryArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) (err error) {
			cat := catalog.FromContext(cmd.Context())

			env, err = func() (*v1alpha1.Environment, error) {
				if envName == "" {
					var options []string
					for _, env := range cat.Environments {
						if _, err := os.Stat(filepath.Join(env.Dir, "cluster.yaml")); err == nil {
							options = append(options, env.Name)
						} else if !errors.Is(err, fs.ErrNotExist) {
							return nil, fmt.Errorf("failed to inspect catalog filesystem for environments: %w", err)
						}
					}
					if len(options) == 0 {
						return nil, fmt.Errorf("none of the available environments supports cluster commands")
					}
					if err := survey.AskOne(&survey.Select{Message: "Select your environment", Options: options}, &envName); err != nil {
						return nil, err
					}
				}
				env := environment.FindByName(cat.Environments, envName)
				if env == nil {
					return nil, fmt.Errorf("could not find env %q", envName)
				}
				return env, nil
			}()
			if err != nil {
				return err
			}

			cat.WithEnvironments([]string{env.Name})

			data, err := os.ReadFile(filepath.Join(env.Dir, "cluster.yaml"))
			if err != nil {
				return fmt.Errorf("reading environment cluster definition file: %w", err)
			}

			if err := sigsyaml.Unmarshal(data, &cluster); err != nil {
				return fmt.Errorf("failed to parse cluster definition: %w", err)
			}

			if cluster.KubeContext == "" {
				return fmt.Errorf("kubecontext must be defined")
			}

			for _, source := range cluster.Sources {
				if source.Kubectl != nil {
					if path := source.Kubectl.Path; path != "" && !strings.HasPrefix(path, "https://") && !strings.HasPrefix(path, "oci://") && !filepath.IsAbs(path) {
						source.Kubectl.Path = filepath.Join(env.Dir, source.Kubectl.Path)
					}
				}
				if source.Helm != nil {
					if path := source.Helm.URL; path != "" && !strings.HasPrefix(path, "https://") && !strings.HasPrefix(path, "oci://") && !filepath.IsAbs(path) {
						source.Helm.URL = filepath.Join(env.Dir, path)
					}
				}
			}

			cluster.Env = env
			cluster.Cat = cat
			cluster.Cat.WithEnvironments([]string{env.Name})

			return nil
		},
	}

	cmd.PersistentFlags().StringVarP(&envName, "env", "e", "", "environment name")

	cmd.AddCommand(NewClusterSetupCommand(&cluster))
	cmd.AddCommand(NewClusterDeployCommand(&cluster))
	cmd.AddCommand(NewClusterAuthCommand(&cluster))
	cmd.AddCommand(NewClusterDebugCommand(&cluster))
	cmd.AddCommand(NewClusterDeleteCommand(&cluster))

	return cmd
}

func NewClusterSetupCommand(cluster *k8s.ClusterDefinition) *cobra.Command {
	var deploy bool

	cmd := &cobra.Command{
		Use:  "setup",
		Args: cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cluster.DisableLocalSetup {
				return fmt.Errorf("cannot setup cluster locally: local setup is disabled")
			}
			if deploy && cluster.IsJoyCluster != nil && !*cluster.IsJoyCluster {
				return fmt.Errorf("cannot deploy resources to cluster: target does not manage joy resources")
			}
			if err := k8s.Setup(cmd.Context(), *cluster); err != nil {
				return fmt.Errorf("failed to setup cluster: %w", err)
			}
			if deploy {
				return Deploy(cmd.Context(), *cluster, true, nil)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&cluster.Recreate, "recreate", false, "recreate orbstack cluster")
	cmd.Flags().BoolVar(&deploy, "deploy", false, "deploy environment resources")

	return cmd
}

func NewClusterDeleteCommand(cluster *k8s.ClusterDefinition) *cobra.Command {
	return &cobra.Command{
		Use:  "delete",
		Args: cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cluster.DisableLocalSetup {
				return fmt.Errorf("cannot delete cluster locally: local setup is disabled")
			}
			return shell.Default.
				Dir(cluster.Env.Dir).
				ExecScript(cmd.Context(), cluster.Engine.Delete, shell.WithStdio())
		},
	}
}

func NewClusterAuthCommand(cluster *k8s.ClusterDefinition) *cobra.Command {
	var watch bool
	cmd := &cobra.Command{
		Use: "auth",
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			if cluster.DisableLocalSetup {
				return fmt.Errorf("cannot setup cluster auth: local setup is disabled")
			}
			defer func() {
				if watch && err == nil {
					cluster.Registries.WatchAuth(cmd.Context(), cluster.KubeContext)
				}
			}()
			return cluster.Registries.Auth(cmd.Context(), cluster.KubeContext)
		},
	}

	cmd.Flags().BoolVar(&watch, "watch", false, "watch registry auth for expiration and refresh in background")

	return cmd
}

func NewClusterDeployCommand(cluster *k8s.ClusterDefinition) *cobra.Command {
	var watch bool

	cmd := &cobra.Command{
		Use: "deploy",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cluster.IsJoyCluster != nil && !*cluster.IsJoyCluster {
				return fmt.Errorf("cannot deploy resources to cluster: target does not manage joy resources")
			}
			return Deploy(cmd.Context(), *cluster, watch, args)
		},
	}

	cmd.Flags().BoolVar(&watch, "watch", false, "watch deployed resources for changes")

	return cmd
}

func Deploy(ctx context.Context, cluster k8s.ClusterDefinition, watch bool, projects []string) error {
	cat := catalog.FromContext(ctx)

	projectSet := func() xcontainer.Set[string] {
		if len(projects) == 0 {
			return nil
		}

		projectMappings := map[string]*v1alpha1.Project{}
		for _, project := range cat.Projects {
			projectMappings[project.Name] = project
		}

		result := xcontainer.Set[string]{}
		for _, name := range projects {
			visit(projectMappings, result, name)
		}

		return result
	}()

	filepaths, fileDirs := func() (xcontainer.Set[string], xcontainer.Set[string]) {
		paths := make(xcontainer.Set[string])
		dirs := make(xcontainer.Set[string])

		add := func(value string) {
			dirs.Add(filepath.Dir(value))
			value, _ = filepath.Rel(cat.Dir, value)
			paths.Add(value)
		}

		if cat.Root != nil {
			add(cat.Root.File.Path)
		}

		add(cluster.Env.File.Path)

		for _, project := range cat.Projects {
			if projectSet != nil && !projectSet.Has(project.Name) {
				continue
			}
			add(project.File.Path)
		}

		for _, cross := range cat.Releases.Items {
			for _, release := range cross.Releases {
				if release == nil {
					continue
				}
				if projectSet != nil && !projectSet.Has(release.Project.Name) {
					continue
				}
				add(release.File.Path)
			}
		}

		return paths, dirs
	}()

	initial := make(chan string, len(filepaths))
	for path := range filepaths {
		initial <- path
	}
	close(initial)

	if !watch {
		k8s.DeployResources(ctx, k8s.DeployResourcesParams{Cluster: cluster, Files: initial})
		return nil
	}

	fileChan, err := func() (chan string, error) {
		c := make(chan string, len(filepaths))

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return nil, fmt.Errorf("failed to create file watcher: %w", err)
		}

		for dir := range fileDirs {
			if err := watcher.Add(dir); err != nil {
				fmt.Fprintln(os.Stderr, style.Warning(fmt.Sprintf("failed to setup watch on directory: %s: %v\n", dir, err)))
			}
		}

		go func() {
			defer close(c)
			defer watcher.Close()
			for {
				select {
				case <-ctx.Done():
					return
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Op == fsnotify.Chmod || event.Op == fsnotify.Rename {
						continue
					}
					if path, _ := filepath.Rel(cat.Dir, event.Name); filepaths.Has(path) {
						c <- path
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						continue
					}
					fmt.Fprintln(os.Stderr, fmt.Errorf("error from file watcher: %v", err))
				}
			}
		}()

		return c, nil
	}()
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	defer wg.Wait()

	wg.Go(func() { cluster.Registries.WatchAuth(ctx, cluster.KubeContext) })

	k8s.DeployResources(ctx, k8s.DeployResourcesParams{Cluster: cluster, Files: initial})
	if ctx.Err() != nil {
		return nil
	}
	fmt.Fprintln(os.Stderr, "Initial apply finished. Watching for file changes and refreshing the registry login. Press Ctrl-C to stop.")

	wg.Go(func() { k8s.DeployResources(ctx, k8s.DeployResourcesParams{Cluster: cluster, Files: fileChan}) })

	return nil
}

func visit(mappings map[string]*v1alpha1.Project, result xcontainer.Set[string], name string) {
	proj, ok := mappings[name]
	if !ok {
		return
	}
	for _, dep := range proj.Spec.DependsOn {
		if !result.Has(dep) {
			result.Add(dep)
			visit(mappings, result, dep)
			continue
		}
	}
	result.Add(name)
}

func NewClusterDebugCommand(cluster *k8s.ClusterDefinition) *cobra.Command {
	params := k8s.DebugTargetParams{Cluster: cluster}

	cmd := &cobra.Command{
		Use: "run [release] [pkgPath]",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := shell.Default.Execf(cmd.Context(), "command -v mirrord", nil); err != nil {
				return fmt.Errorf("mirrord must be installed on system to run this command")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			args, params.Subcommand = func() ([]string, []string) {
				if i := cmd.ArgsLenAtDash(); i > -1 {
					return args[:i], args[i:]
				}
				return args, nil
			}()
			params.ReleaseName = func() string {
				if len(args) == 0 {
					return ""
				}
				return args[0]
			}()
			params.PkgPath = func() string {
				if len(args) == 2 {
					return args[1]
				}
				return "."
			}()
			return k8s.DebugTarget(cmd.Context(), params)
		},
	}

	cmd.Flags().BoolVar(&params.Debug, "debug", false, "start a headless session with dlv")
	cmd.Flags().StringVar(&params.Target, "target", "", "target workload to steal traffic from")
	cmd.Flags().Int32Var(&params.Port, "port", 0, "container port number to debug against")
	cmd.Flags().StringVar(&params.MirrordOverrides, "mirrord-overrides", "", "mirrord config file to override defaults")

	return cmd
}
