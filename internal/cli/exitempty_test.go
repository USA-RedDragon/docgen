package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	quietMod = "module example.com/q\n\ngo 1.24.0\n"
	loudMain = "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tfmt.Println(\"one\")\n\tfmt.Fprintln(os.Stderr, \"two\")\n\tfmt.Println(\"three\")\n\tos.Exit(3)\n}\n"
	exitPage = "<!-- docgen:output exec=\"%s\" -->\n<!-- /docgen:output -->\n"
)

func quietRoot(t *testing.T, page string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	tree := map[string]string{"go.mod": quietMod, ".git/HEAD": "ref: refs/heads/main\n", "docs/p.md": page}
	for k, v := range files {
		tree[k] = v
	}
	writeTree(t, root, tree)
	return root
}

func TestOutputEmptyAndExit(t *testing.T) {
	t.Parallel()
	const quiet = "package main\n\nfunc main() {}\n"
	for name, c := range map[string]struct {
		marker string
		files  map[string]string
		want   string
	}{
		"cmd empty":             {"cmd=cmd/q", map[string]string{"cmd/q/main.go": quiet}, "the command printed nothing on stdout"},
		"exec empty":            {`exec="true"`, nil, "the command printed nothing on stdout"},
		"exec blank":            {`exec="echo; echo '  '"`, nil, "the command printed nothing on stdout"},
		"exec stderr only":      {`exec="echo oops >&2; true"`, nil, "its standard error was:\noops"},
		"exec stderr and cd":    {`exec="cd docs && echo gone >&2; true"`, nil, "its standard error was:\ngone"},
		"empty false":           {`exec="true" empty=false`, nil, "add empty=true"},
		"empty bad":             {`exec="true" empty=1`, nil, "empty= is not true or false"},
		"exit nonzero default":  {`exec="exit 3"`, nil, "exit status 3"},
		"exit wrong":            {`exec="exit 3" exit=4`, nil, "exited with status 3, expected 4\n"},
		"exit zero but expect":  {`exec="echo hi" exit=2`, nil, "exited with status 0, expected 2\nhi"},
		"exit stderr shown":     {`exec="echo bad >&2; exit 1" exit=2`, nil, "expected 2\nbad"},
		"exit empty combined":   {`exec="true" exit=0`, nil, "printed nothing on stdout or stderr"},
		"exit 256":              {`exec="true" exit=256`, nil, "exit= is not a number from 0 to 255"},
		"exit negative":         {`exec="true" exit=-1`, nil, "exit= is not a number from 0 to 255"},
		"exit plus":             {`exec="true" exit=+1`, nil, "exit= is not a number from 0 to 255"},
		"exit padded":           {`exec="true" exit=01`, nil, "exit= is not a number from 0 to 255"},
		"exit word":             {`exec="true" exit=no`, nil, "exit= is not a number from 0 to 255"},
		"exit with test":        {`test=q.ExampleX exit=0`, map[string]string{"q_test.go": "package q\n"}, "exit= goes with"},
		"signal":                {`exec="kill -9 $$" exit=0`, nil, "signal"},
		"cmd exit wrong":        {"cmd=cmd/q exit=1", map[string]string{"cmd/q/main.go": loudMain}, "exited with status 3, expected 1\none\ntwo\nthree"},
		"cmd exit mismatch ok0": {"cmd=cmd/q exit=0", map[string]string{"cmd/q/main.go": loudMain}, "exited with status 3, expected 0"},
		"cmd build error":       {"cmd=cmd/q exit=1", map[string]string{"cmd/q/main.go": "package main\n\nfunc main() { x }\n"}, "go build"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := "<!-- docgen:output " + c.marker + " -->\n<!-- /docgen:output -->\n"
			root := quietRoot(t, page, c.files)
			rc, log := docgen(t, root, "update")
			if rc != 1 || !strings.Contains(log, c.want) {
				t.Errorf("update: rc %d, want 1 and %q, log:\n%s", rc, c.want, log)
			}
			if got, _ := os.ReadFile(filepath.Join(root, "docs/p.md")); string(got) != page {
				t.Errorf("update changed the page:\n%s", got)
			}
			if rc, log := docgen(t, root, "check"); rc != 1 {
				t.Errorf("check: rc %d, want 1, log:\n%s", rc, log)
			}
		})
	}
}

func TestOutputEmptyAndExitWork(t *testing.T) {
	t.Parallel()
	root := quietRoot(t, "", map[string]string{
		"cmd/loud/main.go": loudMain,
		"cmd/q/main.go":    "package main\n\nfunc main() {}\n",
		"q_test.go":        "package q\n\nfunc X() {}\n\nfunc ExampleX() {\n\t// Output:\n}\n",
	})
	page := "<!-- docgen:output exec=\"true\" empty=true -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output cmd=cmd/q empty=true -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output exec=\"echo out; echo err >&2; echo out2; exit 7\" exit=7 -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output cmd=cmd/loud exit=3 -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output exec=\"echo only >&2; exit 2\" exit=2 -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output exec=\"echo hi >&2; true\" exit=0 -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output exec=\"cd docs && echo skipped >&2; echo shown\" -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output exec=\"true\" exit=0 empty=true -->\n<!-- /docgen:output -->\n"
	writeTree(t, root, map[string]string{"docs/p.md": page})
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Fatalf("update: rc %d, log:\n%s", rc, log)
	}
	if rc, log := docgen(t, root, "check"); rc != 0 {
		t.Fatalf("check: rc %d, log:\n%s", rc, log)
	}
	b, err := os.ReadFile(filepath.Join(root, "docs/p.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"```text\nout\nerr\nout2\n```",
		"```text\none\ntwo\nthree\n```",
		"```text\nonly\n```",
		"```text\nhi\n```",
		"```text\nshown\n```",
		"empty=true -->\n```text\n\n```\n<!-- /docgen:output -->",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("page has no %q:\n%s", want, b)
		}
	}
}

func TestOutputExampleEmpty(t *testing.T) {
	t.Parallel()
	files := map[string]string{"q_test.go": "package q\n\nfunc X() {}\n\nfunc ExampleX() {\n\t// Output:\n}\n"}
	root := quietRoot(t, "<!-- docgen:output test=.ExampleX -->\n<!-- /docgen:output -->\n", files)
	if rc, log := docgen(t, root, "update"); rc != 1 || !strings.Contains(log, "empty // Output: comment") || !strings.Contains(log, "empty=true") {
		t.Errorf("rc %d, log:\n%s", rc, log)
	}
	root = quietRoot(t, "<!-- docgen:output test=.ExampleX empty=true -->\n<!-- /docgen:output -->\n", files)
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Errorf("empty=true: rc %d, log:\n%s", rc, log)
	}
}

func TestUsageEmptyAndExit(t *testing.T) {
	t.Parallel()
	const quiet = "package main\n\nfunc main() {}\n"
	for name, c := range map[string]struct {
		marker, want string
		rc           int
	}{
		"empty":      {"cmd=cmd/x", "add empty=true", 1},
		"empty true": {"cmd=cmd/x empty=true", "", 0},
		"exit":       {"cmd=cmd/x exit=0", "exit=", 1},
		"empty bad":  {"cmd=cmd/x empty=maybe", "empty= is not true or false", 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := "<!-- docgen:usage " + c.marker + " -->\n<!-- /docgen:usage -->\n"
			root := quietRoot(t, page, map[string]string{"cmd/x/main.go": quiet})
			rc, log := docgen(t, root, "update")
			if rc != c.rc || !strings.Contains(log, c.want) {
				t.Errorf("update: rc %d, want %d and %q, log:\n%s", rc, c.rc, c.want, log)
			}
		})
	}
}
