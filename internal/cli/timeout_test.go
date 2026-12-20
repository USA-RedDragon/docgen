package cli

import (
	"flag"
	"io"
	"strings"
	"testing"
	"time"
)

// loadTimeout returns the timeout setting of the repository at root, for the
// flags args and the environment set.
func loadTimeout(t *testing.T, root string, args []string, set ...string) (time.Duration, error) {
	t.Helper()
	fs := flag.NewFlagSet("docgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	c := bind(fs, root, lookupOf(set...))
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	cfg, err := c.Load()
	return cfg.Timeout, err
}

func TestTimeoutDefault(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{"docs/p.md": "text\n"})
	got, err := loadTimeout(t, root, nil)
	if err != nil || got != 10*time.Minute {
		t.Errorf("timeout %v, err %v, want 10m", got, err)
	}
}

func TestTimeoutValues(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		file   string
		args   []string
		env    []string
		want   time.Duration
		errHas string
	}{
		{name: "file minutes", file: "timeout: 90s\n", want: 90 * time.Second},
		{name: "file hours and minutes", file: "timeout: 1h30m\n", want: 90 * time.Minute},
		{name: "file quoted", file: "timeout: \"45m\"\n", want: 45 * time.Minute},
		{name: "file zero duration", file: "timeout: 0s\n", want: 0},
		{name: "file bare zero", file: "timeout: 0\n", want: 0},
		{name: "file quoted zero", file: "timeout: \"0\"\n", want: 0},
		{name: "env", env: []string{"DOCGEN_TIMEOUT=2m"}, want: 2 * time.Minute},
		{name: "env zero", env: []string{"DOCGEN_TIMEOUT=0"}, want: 0},
		{name: "env over file", file: "timeout: 1m\n", env: []string{"DOCGEN_TIMEOUT=2m"}, want: 2 * time.Minute},
		{name: "flag", args: []string{"-timeout", "30s"}, want: 30 * time.Second},
		{name: "flag zero", args: []string{"-timeout", "0"}, want: 0},
		{name: "flag over env and file", file: "timeout: 1m\n", env: []string{"DOCGEN_TIMEOUT=2m"}, args: []string{"-timeout=3s"}, want: 3 * time.Second},
		{name: "file negative", file: "timeout: -1s\n", errHas: "timeout"},
		{name: "file garbage", file: "timeout: soon\n", errHas: "timeout"},
		{name: "file number with no unit", file: "timeout: 10\n", errHas: "timeout"},
		{name: "file list", file: "timeout: [1]\n", errHas: "decoding"},
		{name: "env negative", env: []string{"DOCGEN_TIMEOUT=-5m"}, errHas: "timeout"},
		{name: "env garbage", env: []string{"DOCGEN_TIMEOUT=soon"}, errHas: "DOCGEN_TIMEOUT"},
		{name: "env empty", env: []string{"DOCGEN_TIMEOUT="}, errHas: "timeout"},
		{name: "flag negative", args: []string{"-timeout", "-1m"}, errHas: "timeout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"docs/p.md": "text\n"}
			if c.file != "" {
				files[".docgen.yaml"] = c.file
			}
			got, err := loadTimeout(t, pageRepo(t, files), c.args, c.env...)
			if c.errHas != "" {
				if err == nil || !strings.Contains(err.Error(), c.errHas) {
					t.Fatalf("timeout %v, err %v, want an error with %q", got, err, c.errHas)
				}
				return
			}
			if err != nil || got != c.want {
				t.Errorf("timeout %v, err %v, want %v", got, err, c.want)
			}
		})
	}
}

func TestTimeoutErrorsExit(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{"docs/p.md": "text\n"})
	for _, arg := range []string{"-1s", "soon"} {
		rc, log := docgen(t, root, "check", "-timeout", arg)
		if rc == 0 {
			t.Errorf("-timeout %s: rc %d, log:\n%s", arg, rc, log)
		}
	}
	rc, log := docgen(t, root, "check", "-timeout", "-1s")
	if rc != 1 && rc != 2 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "timeout")
}

func TestTimeoutInTheCopyOfANestedRun(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{".docgen.yaml": "timeout: soon\n"})
	if _, err := copySettings(root); err != nil {
		t.Errorf("a nested copy rejects its own timeout key: %v", err)
	}
}

const slowPage = "<!-- docgen:output exec=\"sleep 3; echo done\" -->\n<!-- /docgen:output -->\n"

func TestTimeoutStopsAProgram(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{"docs/p.md": slowPage})
	rc, log := docgen(t, root, "update", "-timeout", "1s")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "sleep 3; echo done: stopped after the 1s timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)")
	wantNotIn(t, log, "signal: interrupt")
}

func TestTimeoutInTheFileStopsAProgram(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{".docgen.yaml": "timeout: 1s\n", "docs/p.md": slowPage})
	rc, log := docgen(t, root, "update")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "stopped after the 1s timeout")
}

func TestZeroTimeoutSetsNoLimit(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{".docgen.yaml": "timeout: 0\n", "docs/p.md": slowPage})
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, readPage(t, root, "docs/p.md"), "done")
}

func TestLongTimeoutLetsAProgramFinish(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{"docs/p.md": slowPage})
	if rc, log := docgen(t, root, "update", "-timeout", "1m"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
}

func TestDefaultTimeoutLetsAProgramFinish(t *testing.T) {
	t.Parallel()
	root := pageRepo(t, map[string]string{"docs/p.md": slowPage})
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
}
