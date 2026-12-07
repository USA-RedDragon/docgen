package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	tableMain = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"# Report\\n\")\n\tfmt.Println(\"| Name | Count |\")\n\tfmt.Println(\"|------|-------|\")\n\tfmt.Println(\"| a | 1 |\")\n}\n"
	jsonMain  = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(`{\"a\": 1}`)\n}\n"
)

func codePage(t *testing.T, page string, files map[string]string) (string, string) {
	t.Helper()
	root := quietRoot(t, page, files)
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Fatalf("update: rc %d, log:\n%s", rc, log)
	}
	b, err := os.ReadFile(filepath.Join(root, "docs/p.md"))
	if err != nil {
		t.Fatal(err)
	}
	return root, string(b)
}

func TestOutputCodeForms(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"cmd/table/main.go": tableMain,
		"cmd/json/main.go":  jsonMain,
		"q_test.go":         "package q\n\nimport \"fmt\"\n\nfunc X() {}\n\nfunc ExampleX() {\n\tfmt.Println(\"- one\")\n\t// Output:\n\t// - one\n}\n",
		"cmd/loud/main.go":  loudMain,
	}
	for name, c := range map[string]struct{ marker, want string }{
		"default":         {"cmd=cmd/json", "```text\n{\"a\": 1}\n```\n"},
		"language":        {"cmd=cmd/json code=json", "```json\n{\"a\": 1}\n```\n"},
		"language text":   {"cmd=cmd/json code=text", "```text\n{\"a\": 1}\n```\n"},
		"unfenced":        {"cmd=cmd/table code=false", "\n# Report\n\n| Name | Count |\n|------|-------|\n| a | 1 |\n"},
		"exec language":   {`exec="echo hi" code=sh`, "```sh\nhi\n```\n"},
		"exec unfenced":   {`exec="echo '**hi**'" code=false`, "\n**hi**\n"},
		"exec trailing":   {`exec="printf 'a\n\n\n'" code=false`, "\na\n"},
		"test language":   {"test=.ExampleX code=yaml", "```yaml\n- one\n```\n"},
		"test unfenced":   {"test=.ExampleX code=false", "\n- one\n"},
		"exit language":   {"cmd=cmd/loud exit=3 code=console", "```console\none\ntwo\nthree\n```\n"},
		"exit unfenced":   {"cmd=cmd/loud exit=3 code=false", "\none\ntwo\nthree\n"},
		"empty unfenced":  {`exec="true" empty=true code=false`, "\n"},
		"blank unfenced":  {`exec="echo '  '" empty=true code=false`, "\n"},
		"empty fenced":    {`exec="true" empty=true code=json`, "```json\n\n```\n"},
		"comment closed":  {`exec="echo '<!-- note -->'" code=false`, "\n<!-- note -->\n"},
		"marker in fence": {`exec="printf '%s\n' '~~~' '<!-- docgen:end -->' '~~~'" code=false`, "\n~~~\n<!-- docgen:end -->\n~~~\n"},
		"marker in span":  {`exec="printf '\140<!-- docgen:end -->\140\n'" code=false`, "\n`<!-- docgen:end -->`\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open := "<!-- docgen:output " + c.marker + " -->"
			root, got := codePage(t, open+"\n<!-- /docgen:output -->\n", files)
			want := open + c.want
			if !strings.HasPrefix(c.want, "\n") {
				want = open + "\n" + c.want
			}
			want += "<!-- /docgen:output -->\n"
			if got != want {
				t.Errorf("page:\n%q\nwant:\n%q", got, want)
			}
			if rc, log := docgen(t, root, "check"); rc != 0 {
				t.Errorf("check: rc %d, log:\n%s", rc, log)
			}
			if err := os.WriteFile(filepath.Join(root, "docs/p.md"), []byte(strings.Replace(got, "\n", "\nstale\n", 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			if rc, log := docgen(t, root, "check"); rc != 1 || !strings.Contains(log, "stale: docs/p.md:1") {
				t.Errorf("stale check: rc %d, log:\n%s", rc, log)
			}
		})
	}
}

func TestOutputCodeUnfencedIsPageText(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"cmd/table/main.go": tableMain,
		"cmd/bad/main.go":   "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"# Mine\\n\")\n\tfmt.Println(\"[gone](nope.md) and [mine](#mine) and [missing](#absent)\")\n}\n",
		"docs/other.md":     "# Other\n",
	}
	page := "[table](#report)\n\n<!-- docgen:output cmd=cmd/table code=false -->\n<!-- /docgen:output -->\n"
	root, _ := codePage(t, page, files)
	if rc, log := docgen(t, root, "check"); rc != 0 {
		t.Errorf("anchor of an unfenced heading: rc %d, log:\n%s", rc, log)
	}
	page = "<!-- docgen:output cmd=cmd/bad code=false -->\n<!-- /docgen:output -->\n"
	root, _ = codePage(t, page, files)
	rc, log := docgen(t, root, "check")
	got := brokenLines(log)
	if rc != 1 || !slices.Equal(got, []string{"docs/p.md:4: #absent", "docs/p.md:4: nope.md"}) {
		t.Errorf("check: rc %d, broken %q, log:\n%s", rc, got, log)
	}
	page = "<!-- docgen:output cmd=cmd/bad code=json -->\n<!-- /docgen:output -->\n"
	root, _ = codePage(t, page, files)
	if rc, log := docgen(t, root, "check"); rc != 0 {
		t.Errorf("fenced output has no links: rc %d, log:\n%s", rc, log)
	}
}

func TestOutputCodeErrors(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"q_test.go":         "package q\n\nimport \"fmt\"\n\nfunc X() {}\n\nfunc ExampleX() {\n\tfmt.Println(\"<!-- docgen:end -->\")\n\t// Output:\n\t// <!-- docgen:end -->\n}\n",
		"cmd/quiet/main.go": "package main\n\nfunc main() {}\n",
	}
	for name, c := range map[string]struct{ marker, want string }{
		"empty value":      {`exec="echo hi" code=""`, "code= is empty"},
		"open tag":         {`exec="echo '<!-- docgen:const pkg=a name=B -->'" code=false`, "the text holds the comment <!-- docgen:const pkg=a name=B -->"},
		"close tag":        {`exec="echo '<!-- /docgen:output -->'" code=false`, "the text holds the comment <!-- /docgen:output -->"},
		"close tag line":   {`exec="printf 'a\n<!-- /docgen:output -->\nb\n'" code=false`, "the text holds the comment <!-- /docgen:output -->"},
		"region mark":      {`exec="echo '<!-- docgen:region x -->'" code=false`, "the text holds the comment <!-- docgen:region x -->"},
		"end mark":         {`exec="echo '<!-- docgen:end -->'" code=false`, "the text holds the comment <!-- docgen:end -->"},
		"spaced":           {`exec="echo '<!--docgen :const-->'" code=false`, "the text holds the comment"},
		"escaped":          {`exec="echo '\<!-- docgen:const -->'" code=false`, "the text holds the comment"},
		"open comment":     {`exec="echo '<!-- never closed'" code=false`, "the HTML comment <!-- never closed, which has no end"},
		"open then closed": {`exec="printf '<!-- a\nb\n'" code=false`, "has no end"},
		"test marker":      {"test=.ExampleX code=false", "the text holds the comment <!-- docgen:end -->"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := "<!-- docgen:output " + c.marker + " -->\n<!-- /docgen:output -->\n"
			root := quietRoot(t, page, files)
			rc, log := docgen(t, root, "update")
			if rc != 1 || !strings.Contains(log, c.want) {
				t.Errorf("update: rc %d, want 1 and %q, log:\n%s", rc, c.want, log)
			}
			if got, _ := os.ReadFile(filepath.Join(root, "docs/p.md")); string(got) != page {
				t.Errorf("update changed the page:\n%s", got)
			}
			if rc, _ := docgen(t, root, "check"); rc != 1 {
				t.Errorf("check: rc %d, want 1", rc)
			}
		})
	}
	for name, c := range map[string]struct{ page, want string }{
		"fenced marker is text": {"<!-- docgen:output exec=\"echo '<!-- docgen:end -->'\" -->\n<!-- /docgen:output -->\n", ""},
		"empty unfenced":        {"<!-- docgen:output cmd=cmd/quiet code=false -->\n<!-- /docgen:output -->\n", "printed nothing on stdout"},
		"doctest":               {"<!-- docgen:output crate=x doctest=y code=rust -->\n<!-- /docgen:output -->\n", "has code= with doctest=; its code is always a rust block"},
		"usage":                 {"<!-- docgen:usage cmd=cmd/quiet code=false -->\n<!-- /docgen:usage -->\n", "has no argument code="},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := quietRoot(t, c.page, files)
			rc, log := docgen(t, root, "update")
			if c.want == "" {
				if rc != 0 {
					t.Errorf("update: rc %d, log:\n%s", rc, log)
				}
				return
			}
			if rc != 1 || !strings.Contains(log, c.want) {
				t.Errorf("update: rc %d, want 1 and %q, log:\n%s", rc, c.want, log)
			}
		})
	}
}

func TestOutputCodeRust(t *testing.T) {
	needCargo(t)
	t.Parallel()
	page := "<!-- docgen:output crate=run-c example=greet code=false -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output crate=run-c example=greet args=\"Ada\" code=md -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output crate=run-c bin=run-c code=false -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output crate=run-c example=fails exit=3 code=false -->\n<!-- /docgen:output -->\n\n" +
		"<!-- docgen:output crate=run-c example=silent empty=true code=false -->\n<!-- /docgen:output -->\n"
	root := rustRepo(t, map[string]string{"docs/p.md": page})
	if rc, log := docgen(t, root, "update"); rc != 0 {
		t.Fatalf("update: rc %d, log:\n%s", rc, log)
	}
	b, err := os.ReadFile(filepath.Join(root, "docs/p.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{"code=false -->\n", "```md\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("page has no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "```text") {
		t.Errorf("page has a text block:\n%s", got)
	}
	if !strings.Contains(got, "example=silent empty=true code=false -->\n<!-- /docgen:output -->") {
		t.Errorf("the empty unfenced body is not empty:\n%s", got)
	}
	if rc, log := docgen(t, root, "check"); rc != 0 {
		t.Errorf("check: rc %d, log:\n%s", rc, log)
	}
	bad := "<!-- docgen:output crate=run-c doctest=shapes::area code=false -->\n<!-- /docgen:output -->\n"
	root = rustRepo(t, map[string]string{"docs/p.md": bad})
	if rc, log := docgen(t, root, "update"); rc != 1 || !strings.Contains(log, "has code= with doctest=") {
		t.Errorf("doctest: rc %d, log:\n%s", rc, log)
	}
}
