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

// Intent: the captain asked for a console line when setup --deploy finishes its apply and enters watch mode, saying Ctrl-C stops it.
func TestDeployWatchPrintsLineAfterApplyAndBeforeWatch(t *testing.T) {
	const finishedPrefix = "Deploy finished."
	const applied = "applied environments/local/env.yaml"

	catalogDir := t.TempDir()
	envPath := filepath.Join(catalogDir, "environments", "local", "env.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(envPath), 0o755))
	writeEnv := func(content string) {
		require.NoError(t, os.WriteFile(envPath, []byte(content), 0o644))
	}
	writeEnv("apiVersion: joy.nesto.ca/v1alpha1\nkind: Environment\nmetadata:\n  name: local\n")

	envFile, err := yml.NewFile(envPath, []byte("apiVersion: joy.nesto.ca/v1alpha1\nkind: Environment\nmetadata:\n  name: local\n"))
	require.NoError(t, err)

	// A kubectl stand-in on PATH: every apply succeeds without touching a cluster.
	binDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "kubectl"), []byte("#!/bin/sh\nexit 0\n"), 0o755))
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	env := &v1alpha1.Environment{
		EnvironmentMetadata: v1alpha1.EnvironmentMetadata{ObjectMeta: metav1.ObjectMeta{Name: "local"}},
		File:                envFile,
	}
	cat := &catalog.Catalog{Dir: catalogDir, Environments: []*v1alpha1.Environment{env}}
	cluster := k8s.ClusterDefinition{KubeContext: "k3d-local", Env: env, Cat: cat}

	// Deploy writes its progress to os.Stderr, so the test reads it through a pipe.
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	originalStderr := os.Stderr
	os.Stderr = writer
	t.Cleanup(func() { os.Stderr = originalStderr })

	lines := make(chan string, 1024)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()

	var seen []string
	waitForLine := func(match func(string) bool) {
		t.Helper()
		timeout := time.After(30 * time.Second)
		for {
			select {
			case line := <-lines:
				seen = append(seen, line)
				if match(line) {
					return
				}
			case <-timeout:
				require.FailNow(t, "timed out waiting for output", strings.Join(seen, "\n"))
			}
		}
	}
	hasPrefix := func(prefix string) func(string) bool {
		return func(line string) bool { return strings.HasPrefix(line, prefix) }
	}

	ctx, cancel := context.WithCancel(catalog.ToContext(context.Background(), cat))
	defer cancel()

	deployErr := make(chan error, 1)
	go func() { deployErr <- Deploy(ctx, cluster, true, nil) }()

	waitForLine(hasPrefix(finishedPrefix))

	markerIndex := len(seen) - 1
	require.Equal(t, 1, countLines(seen[:markerIndex], applied), "the initial apply must finish before the line prints: %v", seen)

	// A file change after the line must be applied, which shows the watch is running.
	writeEnv("apiVersion: joy.nesto.ca/v1alpha1\nkind: Environment\nmetadata:\n  name: local\nspec:\n  description: changed\n")
	waitForLine(hasPrefix(applied))

	cancel()
	require.NoError(t, <-deployErr)
	require.NoError(t, writer.Close())
	<-readerDone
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
