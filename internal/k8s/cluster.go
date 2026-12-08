package k8s

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"
	sigsyaml "sigs.k8s.io/yaml"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/davidmdm/x/xcontainer"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/shell"
	"github.com/nestoca/joy/internal/wait"
	"github.com/nestoca/joy/pkg/catalog"
)

var (
	sh        = shell.Default
	withStdio = []shell.ExecOption{shell.WithStdin(os.Stdin), shell.WithStdout(os.Stdout), shell.WithStderr(os.Stderr)}
)

type Engine struct {
	Start  string `json:"start"`
	Delete string `json:"delete"`
}

type ClusterDefinition struct {
	KubeContext       string                `json:"kubeContext"`
	Engine            Engine                `json:"engine"`
	DisableLocalSetup bool                  `json:"disableLocalSetup"`
	IsJoyCluster      *bool                 `json:"isJoyCluster"`
	SetupCommands     []SetupCommand        `json:"setupCommands"`
	Registries        Registries            `json:"registries"`
	Sources           map[string]Source     `json:"sources"`
	JoyOperator       JoyOperatorDefinition `json:"joyOperator"`
	RequiredProjects  []string              `json:"requiredProjects"`
	Recreate          bool                  `json:"-"`
	Env               *v1alpha1.Environment `json:"-"`
	Cat               *catalog.Catalog      `json:"-"`
}

type JoyOperatorDefinition struct {
	Image   string `json:"image"`
	Version string `json:"version"`
	Chart   string `json:"chart"`
}

type SetupCommand struct {
	Msg          string `json:"msg"`
	Value        string `json:"cmd"`
	InheritStdio bool   `json:"inheritStdio"`
}

func (cmd *SetupCommand) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err == nil {
		cmd.Value = raw
		return nil
	}
	type alt SetupCommand
	return json.Unmarshal(data, (*alt)(cmd))
}

func Setup(ctx context.Context, cluster ClusterDefinition) error {
	if err := configureKubelet(); err != nil {
		return fmt.Errorf("failed to configure orbstack kubelet: %w", err)
	}

	if cluster.Recreate {
		fmt.Println("deleting cluster if present")
		if err := sh.Dir(cluster.Env.Dir).Execf(ctx, cluster.Engine.Delete, nil); err != nil {
			return fmt.Errorf("failed to delete local cluster: %w", err)
		}
	}

	fmt.Println("starting cluster")
	if err := sh.Dir(cluster.Env.Dir).Execf(ctx, cluster.Engine.Start, nil); err != nil {
		return fmt.Errorf("failed to start local cluster: %w", err)
	}

	if context, err := sh.ExecfStdout(ctx, "kubectl config current-context", nil); err != nil {
		return fmt.Errorf("failed to get current kube-context: %w", err)
	} else if string(context) != cluster.KubeContext {
		if err := sh.Execf(ctx, "kubectl config use-context %s", []any{cluster.KubeContext}); err != nil {
			return fmt.Errorf("failed to set kube-context to use %q: %w", cluster.KubeContext, err)
		}
	}

	if err := wait.Eventually(
		ctx,
		func(ctx context.Context) error {
			return sh.Execf(ctx, "kubectl get --context %s ns default", []any{cluster.KubeContext})
		},
		wait.WithTicker("testing for cluster readiness"),
	); err != nil {
		return fmt.Errorf("failed to ping cluster: %w", err)
	}

	for _, cmd := range cluster.SetupCommands {
		options := func() []shell.ExecOption {
			if !cmd.InheritStdio {
				return nil
			}
			return withStdio
		}()

		msg := cmp.Or(cmd.Msg, "anonymous-setup")
		run := func(ctx context.Context) error {
			return sh.Dir(cluster.Env.File.Dir()).Execf(ctx, cmd.Value, nil, options...)
		}

		if err := func() error {
			if cmd.InheritStdio {
				fmt.Println(msg)
				return run(ctx)
			}
			return wait.TickFunc(ctx, msg, run)
		}(); err != nil {
			return fmt.Errorf("failed to run:\n%s\n\n%w", cmd.Value, err)
		}
	}

	if err := ensureNamespace(ctx, "argocd", cluster.KubeContext); err != nil {
		return fmt.Errorf("failed to ensure argocd namespace: %w", err)
	}

	if err := cluster.Registries.Auth(ctx, cluster.KubeContext); err != nil {
		return fmt.Errorf("failed to authenticate registries: %w", err)
	}

	if cluster.Sources == nil {
		cluster.Sources = map[string]Source{}
	}

	cluster.Sources["argocd"] = Source{
		Helm: &HelmSource{
			URL:         "https://github.com/argoproj/argo-helm/releases/download/argo-cd-10.9.0/argo-cd-10.9.0.tgz",
			Namespace:   "argocd",
			Release:     "argo-cd",
			KubeContext: cluster.KubeContext,
			Values: strings.NewReader(`
        configs:
          params:
            server.insecure: true
          cm:
            users.anonymous.enabled: "true"
            resource.customizations.health.gateway.networking.k8s.io_HTTPRoute: |
              hs = {}
              hs.status = "Healthy"
              hs.message = "HTTPRoute health checks are disabled for local clusters"
              return hs
            resource.customizations.health.keda.sh_ScaledObject: |
              hs = {}
              hs.status = "Healthy"
              hs.message = "ScaledObject health checks are disabled for local clusters"
              return hs
          rbac:
            policy.default: role:admin
      `),
		},
	}

	joyOperatorVersion := cmp.Or(cluster.JoyOperator.Version, "latest")

	cluster.Sources["joy-operator"] = Source{
		Helm: &HelmSource{
			URL:         cmp.Or(cluster.JoyOperator.Chart, "oci://ghcr.io/nestoca/joy-operator-chart"),
			Namespace:   "argocd",
			KubeContext: cluster.KubeContext,
			Version:     joyOperatorVersion,
			Release:     "joy-operator",
			Values: map[string]any{
				"image":   cmp.Or(cluster.JoyOperator.Image, "ghcr.io/nestoca/joy-operator"),
				"version": joyOperatorVersion,
				"environmentDestinations": map[string]any{
					cluster.Env.Name: map[string]any{
						"server":    "https://kubernetes.default.svc",
						"namespace": "default",
					},
				},
				"installCrds": true,
			},
		},
	}

	type Result struct {
		Name    string
		Err     error
		Elapsed time.Duration
	}
	results := make(chan Result, len(cluster.Sources))
	var wg sync.WaitGroup

	fmt.Fprintln(os.Stderr, "applying", strings.Join(slices.Sorted(maps.Keys(cluster.Sources)), ", "))

	for name, source := range cluster.Sources {
		wg.Go(func() {
			if source.Helm != nil {
				if source.Helm.Release == "" {
					source.Helm.Release = name
				}
				source.Helm.KubeContext = cluster.KubeContext
			}
			if source.Kubectl != nil {
				source.Kubectl.KubeContext = cluster.KubeContext
			}

			start := time.Now()
			err := source.Apply(ctx)
			elapsed := time.Since(start)

			results <- Result{
				Name:    name,
				Err:     err,
				Elapsed: elapsed.Round(100 * time.Millisecond),
			}
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var done int

	var failedSetup bool
	for result := range results {
		done++
		if result.Err != nil {
			failedSetup = true
			fmt.Fprintf(os.Stderr, "  (%d/%d) %s: failed to apply after %s: %v\n", done, len(cluster.Sources), result.Name, result.Elapsed, result.Err)
		} else {
			fmt.Fprintf(os.Stderr, "  (%d/%d) %s: succeeded after %s\n", done, len(cluster.Sources), result.Name, result.Elapsed)
		}
	}

	if failedSetup {
		return fmt.Errorf("failed to setup cluster dependencies")
	}

	if requiredProjects := xcontainer.ToSet(cluster.RequiredProjects); len(requiredProjects) > 0 {
		fmt.Fprintln(os.Stderr, "setting up required projects")

		catalogRelative := func(value string) string {
			result, _ := filepath.Rel(cluster.Cat.Dir, value)
			return result
		}

		files := []string{"catalog.yaml", catalogRelative(cluster.Env.File.Path)}

		var projects []string
		for _, proj := range cluster.Cat.Projects {
			if requiredProjects.Has(proj.Name) {
				files = append(files, catalogRelative(proj.File.Path))
				projects = append(projects, proj.Name)
			}
		}

		if missingProjects := requiredProjects.Difference(xcontainer.ToSet(projects)); len(missingProjects) > 0 {
			return fmt.Errorf("required projects not found: %s", strings.Join(missingProjects.Collect(), ", "))
		}

		var releases []string
		for _, cross := range cluster.Cat.Releases.Items {
			for _, rel := range cross.Releases {
				if rel == nil || rel.Project == nil || !requiredProjects.Has(rel.Project.Name) {
					continue
				}
				files = append(files, catalogRelative(rel.File.Path))
				releases = append(releases, rel.Name)
			}
		}

		DeployResources(ctx, DeployResourcesParams{
			Files:   asClosedChan(files),
			Cluster: cluster,
		})

		ctx, cancel := context.WithCancel(ctx)
		defer cancel()

		e := make(chan error, len(releases))

		fmt.Fprintln(os.Stderr, "waiting for required project releases to become ready:", strings.Join(releases, ", "))

		var wg sync.WaitGroup
		for _, release := range releases {
			wg.Go(func() {
				var deployment string
				if err := wait.Eventually(
					ctx,
					func(ctx context.Context) error {
						output, err := sh.ExecfStdout(ctx, "kubectl --context %s get deployment -l release=%s -o name", []any{cluster.KubeContext, release})
						if err != nil {
							return err
						}
						fields := strings.Fields(string(output))
						if len(fields) == 0 {
							return fmt.Errorf("no deployment for release found")
						}
						for _, suffix := range []string{"-api", "-frontend", "-redis"} {
							for _, field := range fields {
								if strings.HasSuffix(field, suffix) {
									deployment = field
									return nil
								}
							}
						}
						return fmt.Errorf("no deployment with expected suffix found")
					},
					wait.WithInterval(time.Second),
					wait.WithTimeout(time.Minute),
				); err != nil {
					e <- fmt.Errorf("error waiting release %s deployment to be created: %w", release, err)
					return
				}
				if deployment == "" {
					e <- fmt.Errorf("failed to find corresponding api/frontend/redis deployment for release: %s", release)
					return
				}

				fmt.Printf("found release %s deployment: %s: waiting for it to become healthy\n", release, deployment)

				if err := sh.Execf(ctx, "kubectl --context %s rollout status --timeout=2m %s", []any{cluster.KubeContext, deployment}); err != nil {
					e <- fmt.Errorf("failed to watch release %s deployment become healthy: %w", release, err)
				}
			})
		}

		go func() {
			wg.Wait()
			close(e)
		}()

		if err := <-e; err != nil {
			return fmt.Errorf("failed to wait for releases to become ready: %w", err)
		}
	}

	fmt.Println("cluster setup and operational")

	return nil
}

type DeployResourcesParams struct {
	Files   <-chan string
	Cluster ClusterDefinition
}

func DeployResources(ctx context.Context, params DeployResourcesParams) {
	var wg sync.WaitGroup
	defer wg.Wait()

	ensureNamespace(ctx, params.Cluster.Env.Name, params.Cluster.KubeContext)

	sh := sh.Dir(params.Cluster.Cat.Dir)

	for range 8 {
		wg.Go(func() {
			for path := range params.Files {
				err := func() error {
					data, err := os.ReadFile(filepath.Join(params.Cluster.Cat.Dir, path))
					if err != nil {
						return err
					}
					var resource metav1.TypeMeta
					if err := sigsyaml.Unmarshal(data, &resource); err != nil {
						return err
					}

					var nsOption string
					if resource.Kind == "Release" {
						nsOption = "-n " + params.Cluster.Env.Name
					}

					return sh.Execf(
						ctx,
						"kubectl --context %s apply -f %s %s",
						[]any{params.Cluster.KubeContext, path, nsOption},
					)
				}()
				if err != nil {
					fmt.Fprintf(os.Stderr, "failed to process %q: %v\n", path, err)
					continue
				}
				fmt.Fprintf(os.Stderr, "applied %s\n", path)
			}
		})
	}
}

func asClosedChan[T any](list []T) <-chan T {
	c := make(chan T, len(list))
	for _, value := range list {
		c <- value
	}
	close(c)
	return c
}

func configureKubelet() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get user home directory: %w", err)
	}

	kubeletConfigPath := filepath.Join(homeDir, ".orbstack/config/kubelet.conf")

	data, err := os.ReadFile(kubeletConfigPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if err := os.MkdirAll(filepath.Dir(kubeletConfigPath), 0o755); err != nil {
				return fmt.Errorf("failed to create kubelet conf dir: %w", err)
			}
			if err := os.WriteFile(kubeletConfigPath, []byte("maxPods: 255"), 0o644); err != nil {
				return fmt.Errorf("failed to configure orbstack kubelet: %w", err)
			}
			return nil
		}
		return fmt.Errorf("failed to read orbstack kubelet config: %w", err)
	}

	config := make(map[string]any)
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to umarshal kubelet conf: %w", err)
	}

	if maxPods, _ := config["maxPods"].(int); maxPods >= 255 {
		return nil
	}

	config["maxPods"] = 255

	data, err = yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal kubelet config: %w", err)
	}

	return os.WriteFile(kubeletConfigPath, data, 0o644)
}
