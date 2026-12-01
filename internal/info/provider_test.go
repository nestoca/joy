package info

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetCommitsMetadata(t *testing.T) {
	dir := setupMonorepo(t)
	provider := NewProvider("", "", "", "")

	cases := []struct {
		Name     string
		Subpaths []string
		Expected []string
	}{
		{
			Name:     "no subpaths returns all commits",
			Subpaths: nil,
			Expected: []string{"touch shared", "touch b", "touch a"},
		},
		{
			Name:     "single subpath only returns matching commits",
			Subpaths: []string{"apps/a"},
			Expected: []string{"touch a"},
		},
		{
			Name:     "multiple subpaths return commits touching any of them",
			Subpaths: []string{"apps/a", "packages/shared"},
			Expected: []string{"touch shared", "touch a"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			commits, err := provider.GetCommitsMetadata(dir, "v1", "v2", tc.Subpaths)
			require.NoError(t, err)

			var messages []string
			for _, commit := range commits {
				messages = append(messages, commit.Message)
			}
			require.Equal(t, tc.Expected, messages)
		})
	}
}

func setupMonorepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	runGit(t, dir, "init", "--initial-branch=master")
	commitFile(t, dir, "README.md", "init")
	runGit(t, dir, "tag", "v1")
	commitFile(t, dir, "apps/a/file.txt", "touch a")
	commitFile(t, dir, "apps/b/file.txt", "touch b")
	commitFile(t, dir, "packages/shared/file.txt", "touch shared")
	runGit(t, dir, "tag", "v2")
	return dir
}

func commitFile(t *testing.T, dir, file, message string) {
	t.Helper()

	path := filepath.Join(dir, file)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(message), 0o644))
	runGit(t, dir, "add", file)
	runGit(t, dir, "commit", "--message", message)
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))
}

func TestParseCommitsGitHubAuthors(t *testing.T) {
	data := "{\"sha\":\"aaa\",\"login\":\"alice\"}\n{\"sha\":\"bbb\",\"login\":\"bob\"}\n{\"sha\":\"ccc\",\"login\":\"carol\"}"

	authors, err := parseCommitsGitHubAuthors(data)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"aaa": "alice", "bbb": "bob", "ccc": "carol"}, authors)
}

func TestParseCommitsGitHubAuthorsEmpty(t *testing.T) {
	authors, err := parseCommitsGitHubAuthors("")
	require.NoError(t, err)
	require.Empty(t, authors)
}
