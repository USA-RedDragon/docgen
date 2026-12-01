package remote

import (
	"strings"
	"testing"
)

func TestCheckMount(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		mount map[string]string
		want  string
	}{
		{nil, ""},
		{map[string]string{"docs/reference/": "docs/reference/rust/", "README.md": "docs/upstream.md", "docs/": "site/"}, ""},
		{map[string]string{"": "docs/"}, `mount: key "" is empty`},
		{map[string]string{"docs/": ""}, `mount: docs/: value "" is empty`},
		{map[string]string{"/docs/": "docs/"}, `mount: key "/docs/" is absolute; give a path relative to the repository root`},
		{map[string]string{"docs/": "/srv/docs/"}, `mount: docs/: value "/srv/docs/" is absolute`},
		{map[string]string{`docs\a.md`: "a.md"}, `mount: key "docs\\a.md" holds a \; separate the parts of a path with /`},
		{map[string]string{"./": "docs/"}, `mount: key "./" is the repository root; give a directory or a file in it`},
		{map[string]string{"/": "docs/"}, `mount: key "/" is absolute`},
		{map[string]string{"docs/": "."}, `mount: docs/: value "." is the repository root`},
		{map[string]string{"../docs/": "docs/"}, `mount: key "../docs/" leaves the repository`},
		{map[string]string{"docs/": "a/../../b/"}, `mount: docs/: value "a/../../b/" leaves the repository`},
		{map[string]string{"docs/..": "a"}, `mount: key "docs/.." leaves the repository`},
		{map[string]string{"docs//ref/": "a/"}, `mount: key "docs//ref/" is not a clean path; give docs/ref/`},
		{map[string]string{"./docs/": "a/"}, `mount: key "./docs/" is not a clean path; give docs/`},
		{map[string]string{"docs/": "a/./b/"}, `mount: docs/: value "a/./b/" is not a clean path; give a/b/`},
		{map[string]string{"docs/": "site.md"}, "mount: docs/ is a directory, so its value site.md must end in /"},
		{map[string]string{"README.md": "site/"}, "mount: README.md is a file, so its value site/ must not end in /"},
		{map[string]string{"docs": "a", "docs/": "b/"}, "mount: keys docs and docs/ name one path; give one"},
	} {
		err := Repo{URL: "u", Ref: "v1", Mount: c.mount}.Check()
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.HasPrefix(err.Error(), c.want)) {
			t.Errorf("%q: %v, want %q", c.mount, err, c.want)
		}
	}
}

func TestMountPath(t *testing.T) {
	t.Parallel()
	r := Repo{Mount: map[string]string{
		"docs/":           "site/",
		"docs/reference/": "site/reference/rust/",
		"docs/guide.md":   "site/guides/upstream.md",
		"README.md":       "site/upstream.md",
	}}
	for rel, want := range map[string]string{
		"docs/a.md":                "site/a.md",
		"docs/img/x.png":           "site/img/x.png",
		"docs/reference/attrs.md":  "site/reference/rust/attrs.md",
		"docs/reference":           "site/reference/rust",
		"docs":                     "site",
		"docs/guide.md":            "site/guides/upstream.md",
		"README.md":                "site/upstream.md",
		"docs/reference/deep/b.md": "site/reference/rust/deep/b.md",
	} {
		got, ok := r.MountPath(rel)
		if !ok || got != want {
			t.Errorf("MountPath(%q) = %q, %v, want %q", rel, got, ok, want)
		}
	}
	for _, rel := range []string{"README", "docsx/a.md", "src/lib.rs", "doc", "README.md/x"} {
		if got, ok := r.MountPath(rel); ok {
			t.Errorf("MountPath(%q) = %q, want no path", rel, got)
		}
	}
	if got, ok := (Repo{}).MountPath("docs/a.md"); ok {
		t.Errorf("no mount: %q", got)
	}
}
