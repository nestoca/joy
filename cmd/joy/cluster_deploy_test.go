package main

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/k8s"
	"github.com/nestoca/joy/internal/yml"
	"github.com/nestoca/joy/pkg/catalog"
)

const (
	initialApplyFinishedPrefix = "Initial apply finished."
	appliedEnvLine             = "applied environments/local/env.yaml"
	envYAML                    = "apiVersion: joy.nesto.ca/v1alpha1\nkind: Environment\nmetadata:\n  name: local\n"
)

// deployWatchFixture is a catalog with one environment file and a kubectl stand-in on PATH.
type deployWatchFixture struct {
	ctx     context.Context
	cluster k8s.ClusterDefinition
	envPath string
	binDir  string
	lines   chan string
}

func newDeployWatchFixture(t *testing.T, registries k8s.Registries, kubectlScript string) *deployWatchFixture {
	t.Helper()

	catalogDir := t.TempDir()
	envPath := filepath.Join(catalogDir, "environments", "local", "env.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(envPath), 0o755))
	require.NoError(t, os.WriteFile(envPath, []byte(envYAML), 0o644))

	envFile, err := yml.NewFile(envPath, []byte(envYAML))
	require.NoError(t, err)

	binDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "kubectl"), []byte(kubectlScript), 0o755))
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	env := &v1alpha1.Environment{
		EnvironmentMetadata: v1alpha1.EnvironmentMetadata{ObjectMeta: metav1.ObjectMeta{Name: "local"}},
		File:                envFile,
	}
	cat := &catalog.Catalog{Dir: catalogDir, Environments: []*v1alpha1.Environment{env}}

	return &deployWatchFixture{
		ctx:     catalog.ToContext(context.Background(), cat),
		cluster: k8s.ClusterDefinition{KubeContext: "k3d-local", Env: env, Cat: cat, Registries: registries},
		envPath: envPath,
		binDir:  binDir,
		lines:   captureStderrLines(t),
	}
}

// captureStderrLines routes os.Stderr through a pipe, since Deploy writes its progress there.
func captureStderrLines(t *testing.T) chan string {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	originalStderr := os.Stderr
	os.Stderr = writer
	t.Cleanup(func() {
		os.Stderr = originalStderr
		writer.Close()
	})

	lines := make(chan string, 1024)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return lines
}

// waitForLine returns every line seen up to and including the first one matching prefix.
func waitForLine(t *testing.T, lines chan string, prefix string) []string {
	t.Helper()
	var seen []string
	timeout := time.After(30 * time.Second)
	for {
		select {
		case line := <-lines:
			seen = append(seen, line)
			if strings.HasPrefix(line, prefix) {
				return seen
			}
		case <-timeout:
			require.FailNow(t, "timed out waiting for output", strings.Join(seen, "\n"))
		}
	}
}

func countLines(lines []string, prefix string) int {
	count := 0
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			count++
		}
	}
	return count
}

func TestDeployWatchPrintsLineAfterApplyAndBeforeWatch(t *testing.T) {
	// Every apply succeeds without touching a cluster.
	fixture := newDeployWatchFixture(t, nil, "#!/bin/sh\nexit 0\n")

	ctx, cancel := context.WithCancel(fixture.ctx)
	defer cancel()
	deployErr := make(chan error, 1)
	go func() { deployErr <- Deploy(ctx, fixture.cluster, true, nil) }()

	seen := waitForLine(t, fixture.lines, initialApplyFinishedPrefix)
	require.Equal(t, 1, countLines(seen[:len(seen)-1], appliedEnvLine), "the initial apply must finish before the line prints: %v", seen)

	// A file change after the line must be applied, which shows the watch is running.
	require.NoError(t, os.WriteFile(fixture.envPath, []byte(envYAML+"spec:\n  description: changed\n"), 0o644))
	waitForLine(t, fixture.lines, appliedEnvLine)

	cancel()
	require.NoError(t, <-deployErr)
}

func TestDeployWatchStartsRegistryRefreshBeforeInitialApply(t *testing.T) {
	refreshMarker := filepath.Join(t.TempDir(), "refresh-started")

	// The refresh reads the expiry first, so its marker file appears before any apply.
	// The kubectl stand-in waits for that marker, and fails if it never appears.
	expiresInScript := "#!/bin/sh\ntouch " + refreshMarker + "\necho 3600\n"
	kubectlScript := "#!/bin/sh\ni=0\nwhile [ ! -f " + refreshMarker + " ]; do\n  i=$((i+1))\n  [ $i -gt 100 ] && exit 1\n  sleep 0.05\ndone\nexit 0\n"

	fixture := newDeployWatchFixture(t, nil, kubectlScript)
	expiresIn := filepath.Join(fixture.binDir, "expires-in")
	require.NoError(t, os.WriteFile(expiresIn, []byte(expiresInScript), 0o755))
	fixture.cluster.Registries = k8s.Registries{
		"gar": {ExpiresIn: expiresIn},
	}

	ctx, cancel := context.WithCancel(fixture.ctx)
	defer cancel()
	deployErr := make(chan error, 1)
	go func() { deployErr <- Deploy(ctx, fixture.cluster, true, nil) }()

	seen := waitForLine(t, fixture.lines, initialApplyFinishedPrefix)
	require.Equal(t, 1, countLines(seen[:len(seen)-1], appliedEnvLine), "the refresh must not wait for the apply: %v", seen)

	cancel()
	require.NoError(t, <-deployErr)
}
