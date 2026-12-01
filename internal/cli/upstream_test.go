package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestUpstreamBundle checks that testdata/remote/upstream.bundle holds the
// files that its script puts in it, and that the upstream-sha entry of the
// fixture pins its v1.0.0 commit. After a change to a fixture that the bundle
// holds, run sh internal/cli/testdata/remote/upstream.sh, then docgen update.
func TestUpstreamBundle(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	out := filepath.Join(dir, "upstream.bundle")
	cmd := exec.CommandContext(t.Context(), "sh", "testdata/remote/upstream.sh", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("upstream.sh: %v\n%s", err, b)
	}
	want := git(t, dir, "bundle", "list-heads", out)
	got := git(t, dir, "bundle", "list-heads", filepath.Join(must(os.Getwd()), "testdata", "remote", "upstream.bundle"))
	if got != want {
		t.Fatalf("testdata/remote/upstream.bundle is not current; run sh internal/cli/testdata/remote/upstream.sh, then docgen update:\nbundle\n%s\nscript\n%s", got, want)
	}
	repo := filepath.Join(dir, "repo")
	git(t, dir, "init", "-q", repo)
	git(t, repo, "fetch", "-q", out, "refs/tags/v1.0.0")
	sha := git(t, repo, "rev-parse", "FETCH_HEAD^{commit}")
	config := readPage(t, "testdata/remote", ".docgen.yaml")
	if !strings.Contains(config, "upstream-sha:\n    url: upstream.bundle\n    ref: "+sha+"\n") {
		t.Errorf("the upstream-sha entry of testdata/remote/.docgen.yaml does not pin %s; run sh internal/cli/testdata/remote/upstream.sh", sha)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
