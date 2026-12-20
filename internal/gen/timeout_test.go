package gen

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestTimeoutReachesEachRunner(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTree(t, root, map[string]string{"go.mod": goModText})
	g, err := New(root, root, io.Discard, Options{Timeout: 42 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if g.session.Timeout != 42*time.Second {
		t.Errorf("session timeout %v", g.session.Timeout)
	}
	if got := g.session.Nested().Timeout; got != 42*time.Second {
		t.Errorf("nested session timeout %v", got)
	}
	if got := g.cargoRunner().Timeout; got != 42*time.Second {
		t.Errorf("cargo runner timeout %v", got)
	}
}

func TestExecTimeoutStopsACommand(t *testing.T) {
	t.Parallel()
	files := map[string]string{"go.mod": goModText, "docs/p.md": execPage("sleep 5; exit 1")}
	root := t.TempDir()
	writeTree(t, root, files)
	var log strings.Builder
	g, err := New(root, root, &log, Options{Timeout: 300 * time.Millisecond, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Run(t.Context(), root+"/docs", true)
	want := "sleep 5; exit 1: stopped after the 300ms timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err %v, want %q", err, want)
	}
}
