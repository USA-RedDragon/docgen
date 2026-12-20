# Configuration

The settings of `docgen`, with the key in `.docgen.yaml`, the environment variable and the flag of each. The same settings apply to Go and Rust repositories: `module` is also the directory of the Cargo workspace, and `features`, `all-features` and `no-default-features` are for Rust.

## Settings

<!-- docgen:configulator pkg=internal/cli type=Config env=DOCGEN_ -->
| Key                   | Type           | Default | Environment                  | Flag                    | Description                                                                                         |
|-----------------------|----------------|---------|------------------------------|-------------------------|-----------------------------------------------------------------------------------------------------|
| `docs`                | string         | `.`     | `DOCGEN_DOCS`                | —                       | directory to scan for Markdown pages, relative to the repository root                               |
| `module`              | string         | `.`     | `DOCGEN_MODULE`              | `--module`              | directory of the Go module, relative to the repository root                                         |
| `jobs`                | integer        | `0`     | `DOCGEN_JOBS`                | `--jobs`                | -p of each go command; 0 leaves it to go                                                            |
| `timeout`             | string         | `10m`   | `DOCGEN_TIMEOUT`             | `--timeout`             | limit of each command that docgen runs, as a Go duration such as 90s or 1h30m; 0 sets no limit      |
| `tags`                | string         |         | `DOCGEN_TAGS`                | `--tags`                | comma-separated build tags of each go command and package load                                      |
| `depth`               | integer        | `1`     | `DOCGEN_DEPTH`               | —                       | levels of nested docgen:docgen markers; 0 allows none                                               |
| `print`               | string         | `go`    | `DOCGEN_PRINT`               | —                       | how a marker with no print= prints a value: go, raw, config, display or debug; raw runs no code     |
| `vars`                | map of string  |         | —                            | —                       | values of the docgen:var and docgen:text markers, by name                                           |
| `repos`               | map of objects |         | —                            | —                       | other repositories that markers with repo= read, by name                                            |
| `repos.<key>.url`     | string         |         | —                            | —                       | git URL of the repository, or a path relative to the repository root                                |
| `repos.<key>.ref`     | string         |         | —                            | —                       | tag or full commit SHA, a fixed pin                                                                 |
| `repos.<key>.branch`  | string         |         | —                            | —                       | branch whose tip each run reads                                                                     |
| `repos.<key>.module`  | string         |         | —                            | —                       | directory of the Go module and Cargo workspace in the repository                                    |
| `repos.<key>.web`     | string         |         | —                            | —                       | base URL of the repository on the web, in the layout of GitHub                                      |
| `repos.<key>.mount`   | map of string  |         | —                            | —                       | path prefixes of the repository mapped to local paths, for links in text that docgen:include copies |
| `offline`             | boolean        |         | `DOCGEN_OFFLINE`             | `--offline`             | read the repos from the cache alone, with no network                                                |
| `features`            | string         |         | `DOCGEN_FEATURES`            | `--features`            | comma-separated Cargo features of each cargo command, as feature or crate/feature                   |
| `all-features`        | boolean        |         | `DOCGEN_ALL_FEATURES`        | `--all-features`        | enable every feature of each crate that a cargo command builds                                      |
| `no-default-features` | boolean        |         | `DOCGEN_NO_DEFAULT_FEATURES` | `--no-default-features` | leave the default feature of each crate off in each cargo command                                   |
<!-- /docgen:configulator -->

- `vars` holds the values of the [`docgen:var`](markers.md#docgenvar) and [`docgen:text`](markers.md#docgentext) markers. It is a setting of the file only. A key has letters, digits, `_` and `-`.
- `module` is the directory of the Go module, and of the Cargo workspace with the `Cargo.toml` that `crate=` markers read. A repository with a workspace and no `go.mod` needs no other setting.
- `jobs` is the `-p` of each go command, and the `CARGO_BUILD_JOBS` of each cargo command, an integer up to <!-- docgen:const pkg=internal/cli name=maxJobs -->`1024`<!-- /docgen:const -->. 0 adds no `-p`. At most <!-- docgen:const pkg=internal/gen name=maxCommands -->`8`<!-- /docgen:const --> go commands run at once for any value. Use it to limit a small CI runner.
- `timeout` limits each command that docgen runs. See [Limit the time of each command](#limit-the-time-of-each-command).
- `tags` holds letters, digits, `_` and `.`, separated by commas. A `-tags` in `GOFLAGS` also applies.
- `features` is a list of Cargo features, separated by commas or white space, for each cargo command of a Rust marker. An entry is a feature, which applies to each crate that has it, or `crate/feature`, which applies to one crate. An unknown crate or feature is an error that lists the choices. `all-features` and `no-default-features` are `true` or `false`. A Rust marker can replace each of them with `features=`, `allfeatures=` or `nodefaultfeatures=`. See [Cargo features](markers.md#cargo-features).
- `repos` names the other repositories that markers with `repo=` read, each with `url`, and `ref` or `branch`, and optionally `module`, `web` and `mount`. It is a setting of the file only. `mount` maps paths of that repository, a directory with `/` at its end or a file, to the paths of this repository that publish them, so that a link of a page that [`docgen:include`](markers.md#docgeninclude) copies goes to the page here and not to the web. The longest key that holds a path wins, and a path under no key is a URL at the commit. See [Remote repositories](markers.md#remote-repositories) and [Quote another repository](../guides/remote-repos.md).
- `offline` is `true` or `false`, and the default is `false`. With `true`, the repositories of `repos` come from the cache alone. `DOCGEN_OFFLINE=1` and the `-offline` flag set it too.
- `print` is the `print=` of each marker with no `print=`: `go`, `raw` or `config`. With `raw`, these markers run no code. For each value, see [`docgen:const`](markers.md#docgenconst).
- `depth` is at most <!-- docgen:const pkg=internal/cli name=maxDepth -->`8`<!-- /docgen:const -->.
- An unknown key is an error.

## Example

A repository with its pages in `documentation` and its module, or its Cargo workspace, in `v2`:

```yaml
docs: documentation
module: v2
tags: integration,linux
jobs: 4
timeout: 30m
features: serde,core-a/strict
vars:
  version: v1.2.3
```

Pages that quote another repository, with a tag, a branch, a second entry for a Cargo workspace, and an entry whose included reference pages this site publishes under `docs/reference/rust/`:

```yaml
repos:
  upstream:
    url: https://github.com/example/upstream
    ref: v1.2.3
  upstream-tip:
    url: https://github.com/example/upstream
    branch: main
  upstream-rust:
    url: https://github.com/example/upstream
    ref: v1.2.3
    module: crates
  upstream-docs:
    url: https://github.com/example/upstream-rs
    ref: v1.2.3
    mount:
      docs/reference/: docs/reference/rust/
      README.md: docs/rust.md
offline: false
```

## Limit the time of each command

`timeout` is one limit for each command that docgen runs: an example and an `Example` run, the Go and Rust value tests, the programs of `exec=`, `cmd=`, `bin=` and `example=`, cargo builds and `cargo test`, doctests, the downloads of the warm-up, and the recording of states. It is a Go duration, such as `10m`, `90s` or `1h30m`. The default is `10m`, and 0 sets no limit. A negative value, or a value that is not a duration, is an error that names `timeout`. A bare number other than 0 has no unit, so it is an error too.

For the smaller jobs, docgen scales the setting, so the defaults stay as they were and one value moves them all:

| Command | Limit | With the default |
|---|---|---|
| An example, a program, a value test, a doctest, a cargo command, a download of the warm-up | `timeout` | 10 minutes |
| A build or a run of a tool: `docgen:usage`, `docgen:configulator`, and `go env GOFLAGS` | half of `timeout` | 5 minutes |
| The tests of a Go package that record states | twice `timeout` | 20 minutes |

With `timeout: 0`, none of them has a limit. A `docgen:docgen` marker and a `repo=` run use the value of the outer run, and the `timeout` of a `.docgen.yaml` inside a `docgen:docgen` root is ignored.

A cold Rust build on a small machine can take longer than 10 minutes. This file gives it more time:

<!-- docgen:code file=internal/cli/testdata/timeout/.docgen.yaml -->
```yaml
# Longer than the default for a cold build.
timeout: 90m
```
<!-- /docgen:code -->

The same value from the environment or the command line:

```sh
DOCGEN_TIMEOUT=90m docgen check
docgen check -timeout 90m
docgen check -timeout 0   # no limit
```

A page whose commands finish inside the limit is filled as it is with no limit:

<!-- docgen:docgen root=internal/cli/testdata/timeout page=docs/guide-timeout.md -->
#### Before

```
# Deploy log

The deploy script prints:

<!-- docgen:output exec="echo deployed" -->
<!-- /docgen:output -->
```

#### After

````
# Deploy log

The deploy script prints:

<!-- docgen:output exec="echo deployed" -->
```text
deployed
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->

When the limit stops a command, docgen sends it an interrupt, and the error names the command and the limit:

```text
cargo test: stopped after the 10m0s timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)
```

A Ctrl-C does not read as a timeout: the error of the command stays an interrupt.

## Order of precedence

A later item overrides an earlier one:

1. Defaults.
2. The file.
3. Environment variables.
4. Flags and the directory argument.

```sh
# .docgen.yaml has jobs: 4.
DOCGEN_JOBS=2 docgen check          # jobs is 2
DOCGEN_JOBS=2 docgen check -jobs 1  # jobs is 1
```

## The file

- The file is `.docgen.yaml` at the repository root. It is optional.
- `-config` names another file, with the extension `.yaml` or `.yml`. That file must exist.
- The repository root is the nearest directory at or above the working directory with a `.docgen.yaml` file or a `.git` entry, or else the working directory.

## Choose what to scan

docgen scans each Markdown file of the repository.

| Scan | How |
|---|---|
| The whole repository | The default. |
| One directory on each run | `docs: documentation` in `.docgen.yaml` |
| One directory on one run | `docgen update documentation` |

The directory argument replaces `docs` and is relative to the working directory. A marker outside the directory stays as it is.

A scan skips:

- `testdata`, `vendor` and `node_modules`.
- Directories whose names start with `.` or `_`.
- Cargo target directories: a directory named `target` next to a `Cargo.toml`, and a directory of any name that holds the `CACHEDIR.TAG` that cargo writes. A directory named `target` with neither is scanned.
- Paths that git ignores. A directory named by the argument or `docs` is scanned also when git ignores it, and a `.gitignore` below it applies.
- Pages under the `root` of a `docgen:docgen` marker.
- Anything that is not a regular file, such as a symlink.

## Go and Cargo environment

<!-- docgen:doc pkg=. section=Environment -->
docgen runs go with your environment, so `GOPROXY`, `GOWORK` and `GOFLAGS` work as they do for any go command. The go command downloads missing modules at the versions that `go.mod` and `go.sum` pin. Set `GOPROXY=off` to forbid the network. `jobs` adds `-p` to `GOFLAGS` and `tags` adds `-tags`, joined with the value of `go env -w GOFLAGS`.

cargo runs with your environment too, other than `CARGO_TARGET_DIR` and `CARGO_BUILD_TARGET_DIR`: docgen sets the target directory; see Rust crates.

`DOCGEN_OFFLINE=1` makes the repositories of the `repos` setting come from the cache alone, and skips the download of the Go modules and Cargo crates of `exec=` markers; see Remote repositories. git runs with your environment and `GIT_TERMINAL_PROMPT=0`.

`GOTMPDIR` is a new directory for each run, below docgen in the user cache directory, so that builds are not on a tmpfs. docgen removes it at the end of the run, also after an interrupt, so a go command that the interrupt ends leaves no build directory.
<!-- /docgen:doc -->

A cargo command also runs with your environment, so `CARGO_HOME`, `RUSTUP_TOOLCHAIN` and a registry mirror work as they do for cargo. Each cargo command passes `--locked` and builds into the temporary directory of the run. See [How docgen works](../concepts/how-it-works.md#rust-pipeline).

For the commands and flags, see [Command line](command.md).
