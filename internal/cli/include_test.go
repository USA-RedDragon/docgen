package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// upstreamReadme is a page of an upstream repository with a section that has
// links, an image, an anchor in the section and one outside it, and a marker.
const upstreamReadme = `# Up

## Install

Run [the script](scripts/install.sh), read [Usage](#usage) and [Details](#details).

![logo](img/logo.png)

Max is <!-- docgen:const pkg=lim name=Max -->` + "`1`" + `<!-- /docgen:const -->.

### Details

See [the API](/docs/api.md#calls).

## Usage

Use it.

## Twice

## Twice
`

func TestIncludeRemote(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	files := limFile("1")
	files["README.md"] = upstreamReadme
	files["scripts/install.sh"] = "#!/bin/sh\n"
	files["img/logo.png"] = "png"
	files["docs/api.md"] = "# API\n\n## Calls\n"
	sha := u.commit(t, files, "v1.0.0")
	config := "repos:\n" + repoEntry("up", u.url(), "ref", "v1.0.0") + "    web: https://github.com/example/up\n"
	page := "# Fork\n\n## Install\n\n<!-- docgen:include repo=up file=README.md section=Install -->\n<!-- /docgen:include -->\n\n" +
		"## Deep\n\n<!-- docgen:include repo=up file=README.md section=\"Details\" level=5 -->\n<!-- /docgen:include -->\n"
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": page})
	cache := t.TempDir()
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	blob := "https://github.com/example/up/blob/" + sha + "/"
	want := "<!-- docgen:include repo=up file=README.md section=Install -->\n### Install\n\n" +
		"Run [the script](" + blob + "scripts/install.sh), read [Usage](" + blob + "README.md#usage) and [Details](#details).\n\n" +
		"![logo](https://github.com/example/up/raw/" + sha + "/img/logo.png)\n\n" +
		"Max is `1`.\n\n#### Details\n\nSee [the API](" + blob + "docs/api.md#calls).\n<!-- /docgen:include -->\n"
	got := readPage(t, root, "docs/p.md")
	wantIn(t, got, want, "level=5 -->\n##### Details\n\nSee [the API]")
	if rc, log := docgenIn(t, root, cache, "check"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}

	files["README.md"] = strings.Replace(upstreamReadme, "#calls", "#nope", 1)
	delete(files, "scripts/install.sh")
	if err := os.Remove(filepath.Join(u.work, "scripts", "install.sh")); err != nil {
		t.Fatal(err)
	}
	u.commit(t, files, "v2.0.0")
	writeTree(t, root, map[string]string{".docgen.yaml": strings.Replace(config, "v1.0.0", "v2.0.0", 1)})
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	rc, log := docgenIn(t, root, cache, "check")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "broken: docs/p.md:8: "+blob[:len(blob)-len(sha)-1], "/scripts/install.sh\n", "broken: docs/p.md:16: ", "broken: docs/p.md:24: ", "/docs/api.md#nope\n", "docgen: 3 broken")
}

func TestIncludeErrors(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	files := limFile("1")
	files["README.md"] = upstreamReadme
	u.commit(t, files, "v1.0.0")
	config := "repos:\n" + repoEntry("up", u.url(), "ref", "v1.0.0")
	for _, c := range []struct{ marker, want string }{
		{"repo=up file=README.md section=Nope", `README.md has no heading "Nope"; its headings are "Up", "Install", "Details", "Usage", "Twice", "Twice"`},
		{"repo=up file=README.md section=Twice", `README.md has more than one heading "Twice", at line 19 (section=#twice) and line 21 (section=#twice-1); give its anchor`},
		{"repo=up file=README.md section=Install", "the link scripts/install.sh needs the web URL of repo up; set web: of repos.up in .docgen.yaml"},
		{"repo=up file=lim/lim.go", "file=lim/lim.go is not a Markdown page"},
		{"repo=up file=README.md section=Details level=7", "level= must be a number from 1 to 6"},
		{"repo=up file=README.md section=Up level=6", `heading "Install" of README.md would be at level 7`},
		{"file=docs/p.md", "the excerpt is of the page of the marker"},
	} {
		root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": "<!-- docgen:include " + c.marker + " -->\n<!-- /docgen:include -->\n"})
		rc, log := docgenIn(t, root, t.TempDir(), "update")
		if rc != 1 {
			t.Fatalf("%s: rc %d, log:\n%s", c.marker, rc, log)
		}
		wantIn(t, log, c.want)
	}
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": "<!-- docgen:include repo=up file=README.md section=#twice-1 -->\n<!-- /docgen:include -->\n"})
	if rc, log := docgenIn(t, root, t.TempDir(), "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, readPage(t, root, "docs/p.md"), "-->\n# Twice\n<!--")
}

// upstreamGuide is a guide of an upstream repository with a section whose links
// go to pages that the including site publishes at other paths.
const upstreamGuide = `# Setup

## Go

Text of the Go side.

## Rust

Set [rename](../reference/attributes.md#rename), see [the reference](../reference/) and [Go](#go), and read [the README](/README.md#up).

![logo](../img/logo.png)
`

func TestIncludeMount(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	files := limFile("1")
	files["README.md"] = "# Up\n"
	files["docs/guides/setup.md"] = upstreamGuide
	files["docs/reference/attributes.md"] = "# Attributes\n\n## Rename\n"
	files["docs/img/logo.png"] = "png"
	sha := u.commit(t, files, "v1.0.0")
	entry := "repos:\n" + repoEntry("up", u.url(), "ref", "v1.0.0") +
		"    mount:\n      docs/: site/\n      docs/reference/: site/reference/rust/\n      docs/img/logo.png: site/img/up-logo.png\n"
	page := "# Guide\n\n## Go\n\nLocal.\n\n<!-- docgen:include repo=up file=docs/guides/setup.md section=Rust level=2 -->\n<!-- /docgen:include -->\n"
	local := map[string]string{
		"site/guides/setup.md":              page,
		"site/reference/rust/attributes.md": "# Attributes\n\n## Rename\n",
		"site/img/up-logo.png":              "png",
	}
	root := writeRepo(t, map[string]string{".docgen.yaml": entry + "    web: https://github.com/example/up\ndocs: site\n"})
	writeTree(t, root, local)
	cache := t.TempDir()
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	want := "-->\n## Rust\n\nSet [rename](../reference/rust/attributes.md#rename), see [the reference](../reference/rust/) and " +
		"[Go](setup.md#go), and read [the README](https://github.com/example/up/blob/" + sha + "/README.md#up).\n\n" +
		"![logo](../img/up-logo.png)\n<!--"
	wantIn(t, readPage(t, root, "site/guides/setup.md"), want)
	if rc, log := docgenIn(t, root, cache, "check"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}

	writeTree(t, root, map[string]string{"site/reference/rust/attributes.md": "# Attributes\n"})
	if err := os.Remove(filepath.Join(root, "site", "img", "up-logo.png")); err != nil {
		t.Fatal(err)
	}
	rc, log := docgenIn(t, root, cache, "check")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "broken: site/guides/setup.md:10: ../reference/rust/attributes.md#rename\n", "broken: site/guides/setup.md:12: ../img/up-logo.png\n", "docgen: 2 broken")
}

func TestIncludeMountNoWeb(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	files := limFile("1")
	files["docs/guide.md"] = "# Guide\n\nSee [the API](api.md#calls) and [the limits](../lim/lim.go).\n"
	files["docs/api.md"] = "# API\n\n## Calls\n"
	u.commit(t, files, "v1.0.0")
	config := "repos:\n" + repoEntry("up", u.url(), "ref", "v1.0.0") + "    mount:\n      docs/api.md: api/upstream.md\n"
	page := "<!-- docgen:include repo=up file=docs/guide.md -->\n<!-- /docgen:include -->\n"
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": page, "api/upstream.md": "# API\n\n## Calls\n"})
	rc, log := docgenIn(t, root, t.TempDir(), "update")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "the link ../lim/lim.go needs the web URL of repo up")
	writeTree(t, root, map[string]string{".docgen.yaml": config + "      lim/: lim/\n", "lim/lim.go": "package lim\n"})
	if rc, log := docgenIn(t, root, t.TempDir(), "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, readPage(t, root, "docs/p.md"), "See [the API](../api/upstream.md#calls) and [the limits](../lim/lim.go).\n")
}

func TestIncludeLocal(t *testing.T) {
	t.Parallel()
	root := writeRepo(t, map[string]string{
		"guide/setup.md":  "Setup\n=====\n\nSee [the image](img/a.png), [top](#setup), [Install](#install) and [the root](/README.md).\n\nInstall\n-------\n\n[Up](../README.md#readme)\n",
		"guide/img/a.png": "png",
		"README.md":       "# Readme\n",
		"docs/p.md":       "# Page\n\n## Install\n\n<!-- docgen:include file=guide/setup.md -->\n<!-- /docgen:include -->\n",
	})
	if rc, log := docgenIn(t, root, t.TempDir(), "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, readPage(t, root, "docs/p.md"), "-->\n### Setup\n\nSee [the image](../guide/img/a.png), [top](#setup), [Install](#install-1) and [the root](/README.md).\n\n#### Install\n\n[Up](../README.md#readme)\n<!--")
	if rc, log := docgenIn(t, root, t.TempDir(), "check"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
}
