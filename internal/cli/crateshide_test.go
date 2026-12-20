package cli

import (
	"strings"
	"testing"
)

func checkHide(t *testing.T, opts runOptions, root string) {
	t.Helper()
	got := updateTwiceWith(t, opts, root, "docs/p.md")
	wantIn(t, got,
		"| Crate | Kind | Description |",
		"|---|---|---|",
		"| `a` | lib |  |",
	)
	wantNotIn(t, got, "| Path", "| Version", "| Depends on")
}

func TestCratesHide(t *testing.T) {
	t.Parallel()
	needCargo(t)
	checkHide(t, testOptions(t), columnsRepo(t, "hide=Path,VERSION,depends"))
}

func TestCratesHideNoCargo(t *testing.T) {
	t.Parallel()
	opts := noCargoOptions(t)
	checkHide(t, opts, columnsRepo(t, "hide=path,version,depends-on"))
}

func TestCratesHideSpelling(t *testing.T) {
	t.Parallel()
	opts := noCargoOptions(t)
	for _, c := range []struct{ hide, want string }{
		{"depends", "| Crate | Path | Kind | Version | Description |"},
		{"depends-on", "| Crate | Path | Kind | Version | Description |"},
		{"DEPENDS-ON", "| Crate | Path | Kind | Version | Description |"},
		{"description", "| Crate | Path | Kind | Version | Depends on |"},
		{"kind", "| Crate | Path | Version | Depends on | Description |"},
		{`"path, kind"`, "| Crate | Version | Depends on | Description |"},
		{"path,kind,version,depends,description", "| Crate |"},
	} {
		got := updateTwiceWith(t, opts, columnsRepo(t, "hide="+c.hide), "docs/p.md")
		wantIn(t, got, c.want+"\n")
	}
}

func TestCratesHideWithColumns(t *testing.T) {
	t.Parallel()
	opts := noCargoOptions(t)
	got := updateTwiceWith(t, opts, columnsRepo(t, "match=a hide=path,kind,version,depends,description columns=metadata.fixture.owner,metadata.fixture.docs.tier"), "docs/p.md")
	wantIn(t, got,
		"| Crate | owner | tier |\n|---|---|---|\n",
		"| `a` | team \\| one | gold |\n",
	)
}

func TestCratesHideColumnsNotHideable(t *testing.T) {
	t.Parallel()
	opts := noCargoOptions(t)
	rc, log := docgenWith(t, opts, columnsRepo(t, "hide=owner columns=metadata.fixture.owner"), "check")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, `hide= name "owner" is not one of`)
}

func TestCratesHideUnchangedWithout(t *testing.T) {
	t.Parallel()
	opts := noCargoOptions(t)
	got := updateTwiceWith(t, opts, columnsRepo(t, "match=a"), "docs/p.md")
	wantIn(t, got,
		"| Crate | Path | Kind | Version | Depends on | Description |\n|---|---|---|---|---|---|\n| `a` | `crates/a` | lib | 1.0.0 |  |  |\n",
	)
	if strings.Contains(got, "hide") {
		t.Errorf("page mentions hide:\n%s", got)
	}
}

func TestCratesHideErrors(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ marker, want string }{
		"unknown":   {"hide=owner", `hide= name "owner" is not one of path, kind, version, depends, depends-on, description`},
		"crate":     {"hide=path,crate", "hide= cannot hide crate, the key column of the table"},
		"twice":     {"hide=kind,KIND", "hide= names the column Kind twice"},
		"alias dup": {"hide=depends,depends-on", "hide= names the column Depends on twice"},
		"empty":     {`hide=""`, "hide= is empty"},
		"empty key": {"hide=path,,kind", `hide= name "" is not one of`},
		"space":     {`hide="depends on"`, `hide= name "depends on" is not one of`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rc, log := docgen(t, columnsRepo(t, c.marker), "check")
			if rc != 1 {
				t.Fatalf("rc %d, log:\n%s", rc, log)
			}
			wantIn(t, log, c.want)
		})
	}
}
