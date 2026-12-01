# Quote another repository

Show code, values and output of a second repository in your page, at one fixed commit. Use it for a project that builds on a library, a plugin that documents its host, or a fork that quotes its upstream.

## Name the repository

Put each repository in the `repos` setting of `.docgen.yaml`. The file is the only place for it, and no flag or variable sets it. A name has letters, digits, `_` and `-`.

#### The repos of the config file

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream -->
```yaml
upstream:
  url: upstream.bundle
  ref: v1.0.0
  web: https://github.com/example/upstream
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-sha -->
```yaml
upstream-sha:
  url: upstream.bundle
  ref: 7e125a407ab56c8f1a5377dee0ae13217f05a4b7
  web: https://github.com/example/upstream
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-main -->
```yaml
upstream-main:
  url: upstream.bundle
  branch: main
  web: https://github.com/example/upstream
```
<!-- /docgen:code -->
<!-- /site:editor -->

The keys of an entry:

- `url` is a git URL, such as `https://`, `ssh://`, `git@host:path` or `file://`, or a path in your repository, of a repository or of a git bundle file. It is required.
- `ref` is a tag or a full commit SHA.
- `branch` is a branch. An entry has one of `ref` and `branch`.
- `module` is the directory of the Go module and of the Cargo workspace in that repository.
- `web` is the base URL of the repository on the web, for the links of [`docgen:include`](include.md). A GitHub URL needs no `web`.

## Choose a tag, a SHA or a branch

| Key | Pins | Result of `check` |
|---|---|---|
| `ref` with a tag | The commit of the tag at its first fetch. | The same until you change the tag. |
| `ref` with a full SHA | One commit. | The same until you change the SHA. |
| `branch` | The tip of the branch on each run. | Changes after a push to that branch. |

A SHA has all 40 hex digits in lower case, or 64 for a repository with SHA-256 names. A short SHA is an error, since it is not a pin. A tag that the repository does not have is an error that names `branch`.

A tag and a branch can have one name. They act in different ways in CI, so the key states which one you mean and docgen does not guess.

A branch reads its tip with `git ls-remote` on each run. When someone pushes to that branch, `check` can fail in your repository with no change in your repository. In CI, pin a tag or a SHA, and let Renovate move the pin. See [Update the pin with Renovate](#update-the-pin-with-renovate).

#### One page with a tag, a SHA and a branch

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/remote/upstream/README.md -->
```
# Upstream

The upstream project of the fixture: a lamp, a dimmer and a door.

## Install

Run [the install script](scripts/install.sh), then read [Configure](#configure) and [Usage](#usage).

![The logo](docs/logo.svg)

A lamp waits <!-- docgen:const pkg=machine name=DefaultWait -->`250ms`<!-- /docgen:const --> before it starts.

### Configure

The fields are in [the config of the lamp](v2/machine/machine.go).

## Status

Release 1.0.0 is the current release.

## Usage

See [the guides](docs/machines/).
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-main -->
```yaml
upstream-main:
  url: upstream.bundle
  branch: main
  web: https://github.com/example/upstream
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/repo-refs.md -->
#### Before

```
# Pins

## Tag v1.0.0

<!-- docgen:include repo=upstream file=README.md section=Status -->
<!-- /docgen:include -->

## Commit SHA

<!-- docgen:include repo=upstream-sha file=README.md section=Status -->
<!-- /docgen:include -->

## Branch main

<!-- docgen:include repo=upstream-main file=README.md section=Status -->
<!-- /docgen:include -->
```

#### After

```
# Pins

## Tag v1.0.0

<!-- docgen:include repo=upstream file=README.md section=Status -->
### Status

Release 1.0.0 is the current release.
<!-- /docgen:include -->

## Commit SHA

<!-- docgen:include repo=upstream-sha file=README.md section=Status -->
### Status

Release 1.0.0 is the current release.
<!-- /docgen:include -->

## Branch main

<!-- docgen:include repo=upstream-main file=README.md section=Status -->
### Status

Release 1.1.0 is in progress on main.
<!-- /docgen:include -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

The tag and the SHA read release 1.0.0. The branch has moved on, so it reads 1.1.0.

## Choose the module

`module` is the directory of the Go module and of the Cargo workspace in the other repository. With no `module`, docgen uses the `module` of the `.docgen.yaml` at the root of that repository, or else its root. It is a key of the entry and not an argument of a marker, since each marker of one repository uses the same module.

For a Go module and a Cargo workspace in two directories, give two entries with the same `url` and `ref`, and another `module`. The run fetches the commit once.

#### Two entries for one commit, with a module each

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream -->
```yaml
upstream:
  url: upstream.bundle
  ref: v1.0.0
  web: https://github.com/example/upstream
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-rust -->
```yaml
upstream-rust:
  url: upstream.bundle
  ref: v1.0.0
  module: rust
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-settings -->
```yaml
upstream-settings:
  url: upstream.bundle
  ref: v1.0.0
  module: settings
```
<!-- /docgen:code -->
<!-- /site:editor -->

## Add repo= to a marker

A marker with `repo=<name>` reads that repository in place of yours. `file=`, `cmd=` and `root=` are relative to its root, `exec=` runs in its root, and `pkg=` and `crate=` name a package of its module or workspace. A path that leaves the checkout is an error.

`repo=` works on every marker that reads code or files. On `docgen:var` and `docgen:text` it is an error, since a variable comes from the `vars` of your repository. A name that is not in `repos` is an error that lists the names.

#### Code of another repository, with `repo=`

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/machine.go symbol=Lamp.Start -->
```go
func (l *Lamp) Start(now time.Duration) error {
	if l.state == LampOn {
		return ErrBusy
	}
	if l.state == LampOff {
		l.state, l.until = LampOn, now+l.wait
	}
	return nil
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/repo-code.md -->
#### Before

```
<!-- docgen:code repo=upstream file=v2/machine/machine.go symbol=Lamp.Start -->
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=scripts/build.sh region=setup -->
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=scripts/build.sh lines=1-2 -->
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=config/app.toml symbol=server -->
<!-- /docgen:code -->
```

#### After

````
<!-- docgen:code repo=upstream file=v2/machine/machine.go symbol=Lamp.Start -->
```go
func (l *Lamp) Start(now time.Duration) error {
	if l.state == LampOn {
		return ErrBusy
	}
	if l.state == LampOff {
		l.state, l.until = LampOn, now+l.wait
	}
	return nil
}
```
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=scripts/build.sh region=setup -->
```sh
go mod download
go build ./...
```
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=scripts/build.sh lines=1-2 -->
```sh
#!/bin/sh
set -eu
```
<!-- /docgen:code -->

<!-- docgen:code repo=upstream file=config/app.toml symbol=server -->
```toml
[server]
port = 8080 # the default port
hosts = [
  "a.example",
  "b.example",
]
```
<!-- /docgen:code -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

#### A constant of Go, C and Rust, with `repo=`

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/machine.go symbol=DefaultWait -->
```go
const DefaultWait = 250 * time.Millisecond
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/repo/native/limits.h -->
```c
#define LAMP_PORT 4001
#define LAMP_FLAGS (1 << 3)
#define LAMP_RETRIES 3u
#define LAMP_BUFFER 0x400UL
#define LAMP_NAME "lamp" /* shown on the label */

#define LAMP_MASK \
	(LAMP_FLAGS | \
	 0x10)
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/repo-const.md -->
#### Before

```
- Go: <!-- docgen:const repo=upstream pkg=machine name=DefaultWait --><!-- /docgen:const -->
- C: <!-- docgen:const repo=upstream file=native/limits.h name=LAMP_PORT --><!-- /docgen:const -->
- Rust: <!-- docgen:const repo=upstream-rust crate=core-a name=limits::MAX_JOBS --><!-- /docgen:const -->
```

#### After

```
- Go: <!-- docgen:const repo=upstream pkg=machine name=DefaultWait -->`250ms`<!-- /docgen:const -->
- C: <!-- docgen:const repo=upstream file=native/limits.h name=LAMP_PORT -->`4001`<!-- /docgen:const -->
- Rust: <!-- docgen:const repo=upstream-rust crate=core-a name=limits::MAX_JOBS -->`8`<!-- /docgen:const -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

#### Values of go.mod and Cargo.toml, with `repo=`

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/go.mod -->
```
module github.com/USA-RedDragon/docgen/v2

go 1.24.0
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/repo-gomod-cargo.md -->
#### Before

```
- Module: <!-- docgen:gomod repo=upstream field=module --><!-- /docgen:gomod -->
- Toolchain of the tool: <!-- docgen:gomod repo=upstream field=toolchain file=cmd/tool/go.mod --><!-- /docgen:gomod -->
- Crate version: <!-- docgen:cargo repo=upstream-rust field=package.version crate=core-a --><!-- /docgen:cargo -->
```

#### After

```
- Module: <!-- docgen:gomod repo=upstream field=module -->`github.com/USA-RedDragon/docgen/v2`<!-- /docgen:gomod -->
- Toolchain of the tool: <!-- docgen:gomod repo=upstream field=toolchain file=cmd/tool/go.mod -->`go1.24.1`<!-- /docgen:gomod -->
- Crate version: <!-- docgen:cargo repo=upstream-rust field=package.version crate=core-a -->`0.1.0`<!-- /docgen:cargo -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

#### The output of a program, a command and an Example, with `repo=`

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/hello/main.go symbol=main -->
```go
func main() {
	fmt.Println("hello from the fixture")
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/repo-output.md -->
#### Before

```
<!-- docgen:output repo=upstream cmd=v2/examples/hello -->
<!-- /docgen:output -->

<!-- docgen:output repo=upstream exec="head -n 1 v2/go.mod" -->
<!-- /docgen:output -->

<!-- docgen:output repo=upstream test=machine.ExampleLamp -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output repo=upstream cmd=v2/examples/hello -->
```text
hello from the fixture
```
<!-- /docgen:output -->

<!-- docgen:output repo=upstream exec="head -n 1 v2/go.mod" -->
```text
module github.com/USA-RedDragon/docgen/v2
```
<!-- /docgen:output -->

<!-- docgen:output repo=upstream test=machine.ExampleLamp -->
```text
true
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

A marker needs its toolchain, as it does in your repository: Go for a marker that loads or runs Go code, and cargo for a Rust marker that builds.

## How the fetch works

docgen runs `git` from the `PATH`, so these markers need git. It fetches the one commit with no history and checks it out with no `.git`. The files stay in the user cache directory, so later runs reuse them. Nothing writes to a checkout.

- A tag or a SHA in the cache reads no network.
- A branch reads its tip from the server on each run.
- A `url` that is a path in your repository needs no network, and the cache does not hold it.
- The [playground](/playground/) has no git, so a marker with `repo=` is an error there.

## Work offline

Set `offline: true` in `.docgen.yaml`, or run with `DOCGEN_OFFLINE=1` or with the `-offline` flag. docgen then reads the cache alone, as `GOPROXY=off` does for Go modules.

```sh
DOCGEN_OFFLINE=1 docgen check
docgen check -offline
```

- A tag or a SHA that is not in the cache is an error. Run once with the network to fill the cache.
- A branch is the tip of the last run with the network. A notice on standard error names its SHA. When no run has read it, that is an error.

## Read a private repository

git runs with your environment, so your git config, credential helpers and SSH keys apply. It runs with `GIT_TERMINAL_PROMPT=0`, so a missing credential is an error and not a prompt. docgen adds no token to a URL.

Never put a token in `url`, since `.docgen.yaml` is committed. A message shows a URL with its password as `xxxxx`.

On a CI runner, `actions/checkout` gives access to your repository only, not to another private one. Set a git credential before docgen runs. Use a fine-grained token with `contents: read` on the other repository, and store it as a secret:

<!-- docgen:text text="steps:\n  - uses: actions/checkout@v7\n  - name: Let git read the other repository\n    run: git config --global url.\"https://x-access-token:${{{{ secrets.DOCS_READ_TOKEN }}@github.com/\".insteadOf \"https://github.com/\"\n  - uses: USA-RedDragon/docgen@{version}" code=yaml -->
```yaml
steps:
  - uses: actions/checkout@v7
  - name: Let git read the other repository
    run: git config --global url."https://x-access-token:${{ secrets.DOCS_READ_TOKEN }}@github.com/".insteadOf "https://github.com/"
  - uses: USA-RedDragon/docgen@v0.2.2
```
<!-- /docgen:text -->

The `url` in `.docgen.yaml` stays `https://github.com/example/upstream`, and git adds the token. A deploy key works too. Add the private key as a secret, load it with `webfactory/ssh-agent`, and give the entry a `git@github.com:example/upstream.git` URL.

## Update the pin with Renovate

check never looks for a newer tag. A Renovate custom manager can bump the `ref` of an entry with a GitHub `url`:

```json
{
  "customManagers": [
    {
      "customType": "regex",
      "managerFilePatterns": ["/(^|/)\\.docgen\\.yaml$/"],
      "matchStrings": [
        "url: https://github\\.com/(?<depName>[^/\\s]+/[^/\\s]+?)(?:\\.git)?\\s+ref: (?<currentValue>v\\S+)"
      ],
      "datasourceTemplate": "github-tags"
    }
  ]
}
```

The `url` must come before the `ref` in an entry, since the pattern reads them in that order. It bumps tags of GitHub URLs, so a SHA or a branch needs another rule.

## What check reports

- `unused: .docgen.yaml: repo name` is an entry that no marker of a scanned page reads.
- A link of a page to `<web>/blob/<sha>/<path>`, `<web>/tree/<sha>/<path>` or `<web>/raw/<sha>/<path>`, at the commit of an entry that the run reads, must reach a file of that checkout and its anchor. If not, it is a `broken:` result.

For the full rules, see [Remote repositories](../reference/markers.md#remote-repositories). To quote a page of another repository, see [Include a page](include.md).
