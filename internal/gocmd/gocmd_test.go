package gocmd

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func envValues(env []string, key string) []string {
	var out []string
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok && k == key {
			out = append(out, v)
		}
	}
	return out
}

// withEnv returns the environment of the process with each KEY=value of set
// added and the earlier entries of its keys removed.
func withEnv(set ...string) []string {
	drop := map[string]bool{}
	for _, e := range set {
		k, _, _ := strings.Cut(e, "=")
		drop[k] = true
	}
	var env []string
	for _, e := range os.Environ() {
		if k, _, _ := strings.Cut(e, "="); !drop[k] {
			env = append(env, e)
		}
	}
	return append(env, set...)
}

func TestGoEnv(t *testing.T) {
	t.Parallel()
	env := goEnv(withEnv("GOPROXY=https://proxy.example.com", "GOFLAGS=-mod=mod", "GOWORK=/somewhere/go.work", "GOTMPDIR=/old"), 2, []string{"a", "b"}, "DOCGEN_STATES_OUT=/x")
	for k, want := range map[string][]string{
		"GOPROXY":           {"https://proxy.example.com"},
		"GOWORK":            {"/somewhere/go.work"},
		"GOFLAGS":           {"-mod=mod -p=2 -tags=a,b"},
		"GOTMPDIR":          nil,
		"DOCGEN_STATES_OUT": {"/x"},
	} {
		if got := envValues(env, k); !slices.Equal(got, want) {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestGoEnvLeavesParallelismToGo(t *testing.T) {
	t.Parallel()
	if got, want := envValues(goEnv(withEnv("GOFLAGS=-p=3"), 0, nil), "GOFLAGS"), []string{"-p=3"}; !slices.Equal(got, want) {
		t.Errorf("GOFLAGS = %q, want %q", got, want)
	}
}

func TestGoEnvKeepsOthers(t *testing.T) {
	t.Parallel()
	env := goEnv(os.Environ(), 2, nil)
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		switch k {
		case "GOFLAGS", "GOTMPDIR":
		default:
			if !slices.Contains(env, e) {
				t.Errorf("%q is not in the offline environment", e)
			}
		}
	}
}

func TestRunOutput(t *testing.T) {
	t.Parallel()
	out, errOut, err := Run(t.Context(), t.TempDir(), goEnv(os.Environ(), 2, nil), "env", "GOFLAGS", "GOMAXPROCS")
	if err != nil {
		t.Fatalf("go env: %v\n%s", err, errOut)
	}
	if want := "-p=2\n"; !strings.HasPrefix(out, want) {
		t.Errorf("output %q does not start with %q", out, want)
	}
}

func TestRunFailure(t *testing.T) {
	t.Parallel()
	out, errOut, err := Run(t.Context(), t.TempDir(), goEnv(os.Environ(), 2, nil), "no-such-subcommand")
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("err = %v, want an exit error", err)
	}
	if out != "" || !strings.Contains(errOut, "no-such-subcommand") {
		t.Errorf("stdout %q, stderr %q", out, errOut)
	}
}

func TestRunCanceled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := Run(ctx, t.TempDir(), goEnv(os.Environ(), 2, nil), "version"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestGoEnvMergesTags(t *testing.T) {
	t.Parallel()
	for goflags, want := range map[string]string{
		"":                             "-tags=c",
		"-tags=a":                      "-tags=a -tags=a,c",
		"-tags=a,b -p=2":               "-tags=a,b -p=2 -tags=a,b,c",
		"--tags=a":                     "--tags=a -tags=a,c",
		"-tags=x -tags=a":              "-tags=x -tags=a -tags=a,c",
		`"-tags=a b"`:                  `"-tags=a b" -tags=a,b,c`,
		`-ldflags=-tags=z`:             "-ldflags=-tags=z -tags=c",
		`'-gcflags=all=-N -l' -tags=a`: `'-gcflags=all=-N -l' -tags=a -tags=a,c`,
	} {
		if got := oneValue(t, goEnv(withEnv("GOFLAGS="+goflags), 0, []string{"c"}), "GOFLAGS"); got != want {
			t.Errorf("GOFLAGS %q: %q, want %q", goflags, got, want)
		}
	}
	tagged := withEnv("GOFLAGS=-tags=a")
	if got := oneValue(t, goEnv(tagged, 0, nil), "GOFLAGS"); got != "-tags=a" {
		t.Errorf("no tags: %q", got)
	}
	if got := (&Session{Environ: tagged, Tags: []string{"c"}}).BuildTags(t.Context()); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("BuildTags = %q", got)
	}
}
