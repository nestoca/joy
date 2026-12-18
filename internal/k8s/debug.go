package k8s

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"

	"dario.cat/mergo"
	"github.com/davidmdm/x/xcontext"
	"github.com/nestoca/survey/v2"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal"
	"github.com/nestoca/joy/internal/config"
	"github.com/nestoca/joy/internal/release/render"
	"github.com/nestoca/joy/internal/shell"
	"github.com/nestoca/joy/internal/wait"
	"github.com/nestoca/joy/pkg/helm"
)

type DebugTargetParams struct {
	Cluster          *ClusterDefinition
	ReleaseName      string
	PkgPath          string
	Subcommand       []string
	Target           string
	Port             int32
	Debug            bool
	MirrordOverrides string
}

func DebugTarget(ctx context.Context, params DebugTargetParams) error {
	// Determine which release target we are using either via a stdin survey
	// or by searching the catalog for the name provided.
	release, err := func() (*v1alpha1.Release, error) {
		if params.ReleaseName == "" {
			options, err := func() ([]string, error) {
				if params.Cluster.IsJoyCluster != nil && !*params.Cluster.IsJoyCluster {
					return params.Cluster.Cat.GetReleaseNames(), nil
				}
				output, err := shell.Default.ExecfStdout(
					ctx,
					`kubectl --context %s -n %s get releases --template '{{ range .items }}{{ printf "%%s\n" .metadata.name }}{{ end }}'`,
					[]any{params.Cluster.KubeContext, params.Cluster.Env.Name},
				)
				if err != nil {
					return nil, fmt.Errorf("failed to lookup releases from cluster: %w", err)
				}
				return strings.Fields(string(output)), nil
			}()
			if err != nil {
				return nil, fmt.Errorf("failed to determine release options: %w", err)
			}
			if len(options) == 0 {
				return nil, fmt.Errorf("no releases found in cluster")
			}
			if err := survey.AskOne(&survey.Select{Message: "Which release do you want to run?", Options: options}, &params.ReleaseName); err != nil {
				return nil, err
			}
		}
		for _, item := range params.Cluster.Cat.Releases.Items {
			if item.Name != params.ReleaseName {
				continue
			}
			for _, release := range item.Releases {
				if release == nil || release.Environment.Name != params.Cluster.Env.Name {
					continue
				}
				return release, nil
			}
		}
		return nil, fmt.Errorf("release %q not found", params.ReleaseName)
	}()
	if err != nil {
		return err
	}

	if params.Cluster.IsJoyCluster == nil || *params.Cluster.IsJoyCluster {
		// Hydrate the release with the actual values found in cluster so that we can determine the list of possible candidate workloads.
		data, err := shell.Default.ExecfStdout(
			ctx,
			"kubectl --context %s -n %s get release %s -o json",
			[]any{params.Cluster.KubeContext, params.Cluster.Env.Name, release.Name},
		)
		if err != nil {
			return fmt.Errorf("failed to fetch release from api: %w", err)
		}

		release.Spec.Values = nil
		if err := json.Unmarshal(data, release); err != nil {
			return fmt.Errorf("failed to unmarshal release from api into release: %w", err)
		}
	}

	cfg, err := config.Load(ctx, "", params.Cluster.Cat.Dir)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	cache := helm.ChartCache{
		Refs:            cfg.Charts,
		DefaultChartRef: cfg.DefaultChartRef,
		Root:            cfg.JoyCache,
		Puller: helm.CLI{IO: internal.IO{
			Out: io.Discard,
			Err: io.Discard,
			In:  io.NopCloser(strings.NewReader("")),
		}},
	}

	chart, err := cache.GetReleaseChartFS(ctx, release)
	if err != nil {
		return fmt.Errorf("getting chart for release: %s: %w", release.Name, err)
	}

	result, err := render.Render(ctx, render.RenderParams{
		Release: release,
		Chart:   chart,
		Helm:    helm.CLI{},
	})
	if err != nil {
		return fmt.Errorf("failed to render release resources: %w", err)
	}

	decoder := yaml.NewYAMLToJSONDecoder(strings.NewReader(result))

	var workloads []unstructured.Unstructured
	for {
		var resource unstructured.Unstructured
		if err := decoder.Decode(&resource); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to decode kubectl source input: %w", err)
		}
		gk := resource.GetObjectKind().GroupVersionKind().GroupKind()
		if (gk.Group == "apps" && slices.Contains([]string{"Deployment", "StatefulSet", "DaemonSet"}, gk.Kind)) ||
			(gk.Group == "argoproj.io" && gk.Kind == "Rollout") {
			workloads = append(workloads, resource)
		}
	}

	workloadNames := func() (names []string) {
		for _, workload := range workloads {
			names = append(names, workload.GetKind()+"/"+workload.GetName())
		}
		return
	}()

	// find the target workload based on the rendered output, either via a survey or by matching user input.
	// If no input and only one workload, default to that one.
	target, workload, err := func() (result string, workload *unstructured.Unstructured, err error) {
		if target := params.Target; target != "" {
			for i, name := range workloadNames {
				if strings.EqualFold(target, name) {
					return workloadNames[i], &workloads[i], nil
				}
			}
			return "", nil, fmt.Errorf("failed to find a workload with that name for the service")
		}
		switch len(workloadNames) {
		case 0:
			return "", nil, fmt.Errorf("failed to find any workload to debug")
		case 1:
			return workloadNames[0], &workloads[0], nil
		default:
			var idx int
			if err = survey.AskOne(&survey.Select{Message: "Which workload do you want to run?", Options: workloadNames}, &idx); err != nil {
				return
			}
			return workloadNames[idx], &workloads[idx], nil
		}
	}()
	if err != nil {
		return fmt.Errorf("failed to dermine which workload to run: %w", err)
	}

	// Determine the continerPort to match. Use user-provided if available and otherwise build a list and provide a survey.
	containerPort, err := func() (int32, error) {
		if params.Port > 0 {
			return params.Port, nil
		}

		var deployment appsv1.Deployment
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(workload.Object, &deployment); err != nil {
			return 0, fmt.Errorf("failed to convert to structured result: %w", err)
		}

		var ports []corev1.ContainerPort
		for _, container := range deployment.Spec.Template.Spec.Containers {
			ports = append(ports, container.Ports...)
		}
		switch len(ports) {
		case 0:
			return 0, fmt.Errorf("failed to find any ports")
		case 1:
			return ports[0].ContainerPort, nil
		default:

			var options []string
			for _, port := range ports {
				options = append(options, fmt.Sprintf("%s (%d)", cmp.Or(port.Name, "n/a"), port.ContainerPort))
			}

			var idx int
			if err := survey.AskOne(&survey.Select{Message: "Which container port do you want to attach on?", Options: options}, &idx); err != nil {
				return 0, err
			}
			return ports[idx].ContainerPort, nil
		}
	}()
	if err != nil {
		return fmt.Errorf("failed to determine which container port to debug on: %w", err)
	}

	// Run the actual subcommand in a loop, waiting for target workload to be healthy between restarts.

	ctx, cancel := xcontext.WithSignalCancelation(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	mirrordArgs := []string{"mirrord", "exec", "--context", params.Cluster.KubeContext, "--target", strings.ToLower(target), "-f", "/dev/stdin", "--"}

	subcmdArgs := func() []string {
		if len(params.Subcommand) > 0 {
			return params.Subcommand
		}
		if params.Debug {
			return []string{"dlv", "debug", "--headless", "--accept-multiclient", params.PkgPath}
		}
		return []string{"go", "run", params.PkgPath}
	}()

	mirrordConfig := map[string]any{
		"feature": map[string]any{
			"fs": map[string]any{
				"mode":       "write",
				"read_write": "^/etc/",
			},
			"network": map[string]any{
				"incoming": map[string]any{
					"mode":        "steal",
					"ports":       []any{containerPort},
					"http_filter": map[string]any{"header_filter": "^User-Agent: (?!kube-probe)"},
				},
			},
		},
	}

	if file := params.MirrordOverrides; file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read mirrord overrides: %w", err)
		}
		var overrides map[string]any
		if err := yaml.Unmarshal(data, &overrides); err != nil {
			return fmt.Errorf("failed to unmarshal mirrord overrides: %w", err)
		}
		if err := mergo.MergeWithOverwrite(&mirrordConfig, overrides); err != nil {
			return fmt.Errorf("failed to merge mirrord config with overrides: %w", err)
		}
	}

	for {
		fmt.Fprintf(os.Stderr, "launching debug session against %q on port %d.\n\n", target, containerPort)
		if err := shell.Default.Exec(
			ctx,
			append(mirrordArgs, subcmdArgs...),
			shell.WithStdout(os.Stdout),
			shell.WithStderr(os.Stderr),
			shell.WithEnv("MIRRORD_PROGRESS_MODE=off"),
			shell.WithStdin(internal.ToJSONReader(mirrordConfig))); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
				return nil
			}
			fmt.Fprintf(os.Stderr, "debug session ended with error: %v\n\n", err)

			if err := wait.TickFunc(ctx, fmt.Sprintf("waiting for %s to become healthy", target), func(ctx context.Context) error {
				if workload.GroupVersionKind().Kind == "Rollout" {
					return shell.Default.Execf(ctx, "kubectl-argo-rollouts --context %s status --timeout 5m %s", []any{params.Cluster.KubeContext, workload.GetName()})
				}
				return shell.Default.Execf(ctx, "kubectl --context %s rollout status --timeout 5m %s", []any{params.Cluster.KubeContext, target})
			}); err != nil {
				return fmt.Errorf("target did not become healthy: %w", err)
			}
			continue
		}
		return nil
	}
}
