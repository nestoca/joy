package k8s

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/davidmdm/x/xerr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/nestoca/joy/internal/shell"
)

type ClusterRegistry struct {
	URL             string          `json:"url"`
	AuthCommand     string          `json:"auth"`
	ExpiresIn       string          `json:"expiresIn"`
	Helm            bool            `json:"helm"`
	ContainerImages bool            `json:"images"`
	TTL             metav1.Duration `json:"ttl"`
	Namespaces      []string        `json:"namespaces"`
}

type Registries map[string]ClusterRegistry

func (registries Registries) Auth(ctx context.Context, kubecontext string) error {
	errs := make([]error, 0, len(registries))
	for name, registry := range registries {
		if err := registry.Auth(ctx, name, kubecontext); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
	}
	return xerr.JoinOrdered(errs...)
}

func (registries Registries) WatchAuth(ctx context.Context, kubecontext string) {
	var wg sync.WaitGroup
	defer wg.Wait()
	for name, registry := range registries {
		wg.Go(func() {
			registry.WatchAuthForExpiration(ctx, name, kubecontext)
		})
	}
}

func (registry ClusterRegistry) WatchAuthForExpiration(ctx context.Context, name, kubecontext string) {
	if registry.ExpiresIn == "" {
		fmt.Fprintf(os.Stderr, "skipping watch for registry %q: no expiresIn defined\n", name)
		return
	}
	fmt.Fprintf(os.Stderr, "watching registry auth: %s\n", name)
	var (
		errBackoffDuration = 5 * time.Second
		refreshWindow      = 60 * time.Second
		timer              = time.NewTimer(0)
	)
	seconds := func(value int) time.Duration {
		return time.Duration(value) * time.Second
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if err := func() error {
				result, err := shell.Default.ExecfStdout(ctx, registry.ExpiresIn, nil)
				if err != nil {
					return fmt.Errorf("failed to fetch expires: %w", err)
				}
				expiresIn, err := strconv.Atoi(strings.TrimSpace(string(result)))
				if err != nil {
					fmt.Fprintf(os.Stderr, "reinitiating %q registry auth since could not fetch expiresIn: %v\n", name, err)
					if err := registry.Auth(ctx, name, kubecontext); err != nil {
						return err
					}
					timer.Reset(errBackoffDuration)
					return nil
				}
				fmt.Fprintf(os.Stderr, "%s: authentication expires in %s\n", name, seconds(expiresIn))
				if expiresIn := seconds(expiresIn); expiresIn > refreshWindow {
					fmt.Fprintf(os.Stderr, "%s: requeuing in %s\n", name, expiresIn-refreshWindow)
					timer.Reset(expiresIn - refreshWindow)
					return nil
				}
				if err := registry.Auth(ctx, name, kubecontext); err != nil {
					return err
				}
				timer.Reset(0)
				return nil
			}(); err != nil {
				fmt.Fprintf(os.Stderr, "registry %q: %v\n", name, err)
				timer.Reset(errBackoffDuration)
			}
		}
	}
}

func (registry ClusterRegistry) Auth(ctx context.Context, name, kubecontext string) error {
	fmt.Fprintf(os.Stderr, "getting credentials for registry: %s\n", name)

	token, err := sh.ExecfStdout(ctx, registry.AuthCommand, nil)
	if err != nil {
		return fmt.Errorf("failed to authenticate with registry: %w", err)
	}

	registryURL, err := url.Parse(registry.URL)
	if err != nil {
		return fmt.Errorf("failed to parse registry url: %w", err)
	}

	dockerConfig, err := json.Marshal(map[string]any{
		"auths": map[string]any{
			registryURL.Host: map[string]any{
				"username": "oauth2accesstoken",
				"password": string(token),
				"auth":     base64.StdEncoding.EncodeToString(append([]byte("oauth2accesstoken:"), token...)),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to marshal dockerConfig to json representation: %w", err)
	}

	if registry.Helm {
		if err := sh.Execf(
			ctx,
			`kubectl --context %s apply -n argocd --server-side -f -`,
			[]any{kubecontext},
			shell.WithStdin(
				shell.JSONReader(
					&corev1.Secret{
						TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
						ObjectMeta: metav1.ObjectMeta{
							Name:   "argocd-helm-" + name,
							Labels: map[string]string{"argocd.argoproj.io/secret-type": "repository"},
						},
						Type:      corev1.SecretTypeOpaque,
						Immutable: new(false),
						StringData: map[string]string{
							"type":      "helm",
							"url":       registryURL.Host,
							"enableOCI": strconv.FormatBool(registryURL.Scheme == "oci"),
							"username":  "oauth2accesstoken",
							"password":  string(token),
						},
					},
				),
			),
		); err != nil {
			return fmt.Errorf("failed to apply argocd repository helm credentials secret: %w", err)
		}

		if err := sh.Execf(
			ctx,
			`kubectl --context %s apply -n argocd --server-side -f -`,
			[]any{kubecontext},
			shell.WithStdin(
				shell.JSONReader(
					&corev1.Secret{
						TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
						ObjectMeta: metav1.ObjectMeta{
							Name:   "joy-helm-" + name,
							Labels: map[string]string{"joy.nesto.ca/dockerconfigjson": "helm"},
						},
						Type:      corev1.SecretTypeDockerConfigJson,
						Immutable: new(false),
						Data:      map[string][]byte{corev1.DockerConfigJsonKey: dockerConfig},
					},
				),
			),
		); err != nil {
			return fmt.Errorf("failed to apply joy repository helm credentials secret: %w", err)
		}
	}

	if registry.ContainerImages {
		if len(registry.Namespaces) == 0 {
			registry.Namespaces = []string{"default"}
		}
		for _, ns := range registry.Namespaces {
			if err := sh.Execf(
				ctx,
				`kubectl --context %s apply -n %s --server-side -f -`,
				[]any{kubecontext, ns},
				shell.WithStdin(
					shell.JSONReader(
						&corev1.Secret{
							TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
							ObjectMeta: metav1.ObjectMeta{Name: name + "-images"},
							Type:       corev1.SecretTypeDockerConfigJson,
							Immutable:  new(false),
							Data:       map[string][]byte{".dockerconfigjson": dockerConfig},
						},
					),
				),
			); err != nil {
				return fmt.Errorf("failed to apply images dockerconfigjson secret to ns %q: %w", ns, err)
			}
		}
	}

	return nil
}
