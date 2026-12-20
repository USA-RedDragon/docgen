package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/USA-RedDragon/docgen/internal/cargo"
	"github.com/USA-RedDragon/docgen/internal/goprint"
	"github.com/USA-RedDragon/docgen/internal/remote"
	"github.com/USA-RedDragon/docgen/internal/rustsrc"
)

// maxJobs limits the jobs setting. A go command with a huge -p does not finish.
const maxJobs = 1024

// maxDepth limits the depth setting. Each level holds a copy of its root.
const maxDepth = 8

//go:generate go tool configulator -type Config -flags std

// Config holds the settings of a repository. A .docgen.yaml at the repository
// root sets them, the DOCGEN_ variables override the file, and the directory
// argument and the flags override both.
type Config struct {
	Docs    string            `name:"docs" flag:"-" default:"." description:"directory to scan for Markdown pages, relative to the repository root"`
	Module  string            `name:"module" default:"." description:"directory of the Go module, relative to the repository root"`
	Jobs    int               `name:"jobs" default:"0" description:"-p of each go command; 0 leaves it to go"`
	Timeout time.Duration     `name:"timeout" default:"10m" description:"limit of each command that docgen runs, as a Go duration such as 90s or 1h30m; 0 sets no limit"`
	Tags    string            `name:"tags" description:"comma-separated build tags of each go command and package load"`
	Depth   int               `name:"depth" flag:"-" default:"1" description:"levels of nested docgen:docgen markers; 0 allows none"`
	Print   string            `name:"print" flag:"-" default:"go" description:"how a marker with no print= prints a value: go, raw, config, display or debug; raw runs no code"`
	Vars    map[string]string `name:"vars" flag:"-" env:"-" description:"values of the docgen:var and docgen:text markers, by name"`
	Repos   map[string]Repo   `name:"repos" flag:"-" env:"-" description:"other repositories that markers with repo= read, by name"`
	Offline bool              `name:"offline" description:"read the repos from the cache alone, with no network"`

	Features          string `name:"features" description:"comma-separated Cargo features of each cargo command, as feature or crate/feature"`
	AllFeatures       bool   `name:"all-features" description:"enable every feature of each crate that a cargo command builds"`
	NoDefaultFeatures bool   `name:"no-default-features" description:"leave the default feature of each crate off in each cargo command"`
}

// A Repo is an entry of the repos setting: a repository and the commit of it to
// read.
type Repo struct {
	URL    string            `name:"url" description:"git URL of the repository, or a path relative to the repository root"`
	Ref    string            `name:"ref" description:"tag or full commit SHA, a fixed pin"`
	Branch string            `name:"branch" description:"branch whose tip each run reads"`
	Module string            `name:"module" description:"directory of the Go module and Cargo workspace in the repository"`
	Web    string            `name:"web" description:"base URL of the repository on the web, in the layout of GitHub"`
	Mount  map[string]string `name:"mount" description:"path prefixes of the repository mapped to local paths, for links in text that docgen:include copies"`
}

// remoteRepos returns the repos setting in the form of package remote.
func (c Config) remoteRepos() map[string]remote.Repo {
	return remoteRepos(c.Repos)
}

func remoteRepos(repos map[string]Repo) map[string]remote.Repo {
	if len(repos) == 0 {
		return nil
	}
	out := make(map[string]remote.Repo, len(repos))
	for name, r := range repos {
		out[name] = remote.Repo(r)
	}
	return out
}

// checkRepos returns an error for the first entry of repos, in sorted order,
// that is not valid.
func checkRepos(repos map[string]Repo) error {
	for _, name := range slices.Sorted(maps.Keys(repos)) {
		if !validKey(name) {
			return fmt.Errorf("repo name %q is not valid; a name holds only letters, digits, _ and -", name)
		}
		if err := remote.Repo(repos[name]).Check(); err != nil {
			return fmt.Errorf("repos: %s: %w", name, err)
		}
	}
	return nil
}

// validKey reports whether key is a valid name of a var or a repo.
func validKey(key string) bool {
	valid := key != ""
	for _, r := range key {
		valid = valid && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-')
	}
	return valid
}

// Validate implements the configulator interface.
func (c Config) Validate() error {
	if c.Jobs < 0 {
		return fmt.Errorf("jobs is %d; it must be 0 or more", c.Jobs)
	}
	if c.Jobs > maxJobs {
		return fmt.Errorf("jobs is %d; it must be at most %d", c.Jobs, maxJobs)
	}
	if c.Timeout < 0 {
		return fmt.Errorf("timeout is %s; it must be 0 or more", c.Timeout)
	}
	if c.Depth < 0 {
		return fmt.Errorf("depth is %d; it must be 0 or more", c.Depth)
	}
	if c.Depth > maxDepth {
		return fmt.Errorf("depth is %d; it must be at most %d", c.Depth, maxDepth)
	}
	if err := checkPrint(c.Print); err != nil {
		return err
	}
	if err := checkVars(c.Vars); err != nil {
		return err
	}
	if err := checkRepos(c.Repos); err != nil {
		return err
	}
	if _, err := cargo.SplitFeatures(c.Features); err != nil {
		return fmt.Errorf("features: %w", err)
	}
	for _, tag := range c.buildTags() {
		for _, r := range tag {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.' {
				return fmt.Errorf("build tag %q is not valid; a tag holds only letters, digits, _ and dots", tag)
			}
		}
	}
	return nil
}

// checkPrint returns an error for a print setting that is not go, raw, config,
// display or debug.
func checkPrint(value string) error {
	switch value {
	case goprint.PrintGo, goprint.PrintRaw, goprint.PrintConfig, rustsrc.PrintDisplay, rustsrc.PrintDebug:
		return nil
	}
	return fmt.Errorf("print is %q; it must be go, raw, config, display or debug", value)
}

// checkVars returns an error for the first key of vars, in sorted order, that is
// not valid.
func checkVars(vars map[string]string) error {
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		if !validKey(key) {
			return fmt.Errorf("var key %q is not valid; a key holds only letters, digits, _ and -", key)
		}
	}
	return nil
}

// cargoFeatures returns the Cargo features of the features, all-features and
// no-default-features settings. Validate has checked the list.
func (c Config) cargoFeatures() cargo.Features {
	list, _ := cargo.SplitFeatures(c.Features)
	return cargo.Features{List: list, All: c.AllFeatures, NoDefault: c.NoDefaultFeatures}
}

// buildTags returns the tags of the tags setting, which commas or white space
// separate.
func (c Config) buildTags() []string {
	return strings.FieldsFunc(c.Tags, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
}
