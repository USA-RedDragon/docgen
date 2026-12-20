# Show a doc comment

Put a doc comment in a page, so that you write the text once, in the code.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/machine.go symbol=Lamp.Start raw=true -->
```go
// Start turns the Lamp on. It returns ErrBusy while the Lamp is on.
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
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-doc.md -->
#### Before

```
# Start

<!-- docgen:doc pkg=machine name=Lamp.Start -->
<!-- /docgen:doc -->
```

#### After

```
# Start

<!-- docgen:doc pkg=machine name=Lamp.Start -->
Start turns the Lamp on. It returns ErrBusy while the Lamp is on.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

For a field of a struct, give `name=Type.Field`. The doc is the comment above the field, or else the comment at the end of its line:

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/machine.go symbol=Config raw=true -->
```go
// Config configures NewLamp.
type Config struct {
	// Wait is how long the Lamp stays on. 0 means DefaultWait.
	Wait time.Duration
	// Tries is the number of blinks. 0 means 1, and it is at most MaxTries.
	Tries int
	// Name is a label.
	Name string
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-doc-field.md -->
#### Before

```
# Tries

<!-- docgen:doc pkg=machine name=Config.Tries -->
<!-- /docgen:doc -->
```

#### After

```
# Tries

<!-- docgen:doc pkg=machine name=Config.Tries -->
Tries is the number of blinks. 0 means 1, and it is at most MaxTries.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

A promoted field, one of an embedded struct, is not a field of the outer type: name the type that declares it, which the error names. A name of both a field and a method is an error.

For the package doc or one section of it, leave out `name=` or add `section=`:

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/doc.go -->
```go
// Package docgen is the fixture root package of the docgen tests.
package docgen

// ConfigError is the error of a constructor for a field with a value out
// of range.
type ConfigError struct{ Field string }

func (e *ConfigError) Error() string { return "bad " + e.Field }
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/machine.go symbol=package raw=true -->
```go
// Package machine is a small state machine for the docgen tests.
//
// # Rates
//
// A Lamp blinks at these rates:
//   - slow, every [DefaultWait]
//   - fast, every period
//
// # Other
//
// Not copied.
package machine
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-doc-package.md -->
#### Before

```
<!-- docgen:doc pkg=. -->
<!-- /docgen:doc -->

<!-- docgen:doc pkg=machine section=Rates -->
<!-- /docgen:doc -->
```

#### After

```
<!-- docgen:doc pkg=. -->
Package docgen is the fixture root package of the docgen tests.
<!-- /docgen:doc -->

<!-- docgen:doc pkg=machine section=Rates -->
A Lamp blinks at these rates:

  - slow, every [DefaultWait](https://pkg.go.dev/github.com/USA-RedDragon/docgen/v2/machine#DefaultWait)
  - fast, every period
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

Text in backticks in a doc comment is a code span. For all options, see [`docgen:doc`](../reference/markers.md#docgendoc).

## Rust

For a Rust crate, give the package name with `crate=`, and the path of an item or module with `name=`:

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/core-a/src/limits.rs symbol=check_jobs raw=true -->
````rust
/// Checks that jobs is between 1 and [`MAX_JOBS`].
///
/// ```
/// # use core_a::limits::check_jobs;
/// assert_eq!(check_jobs(2), Ok(2));
/// ```
pub fn check_jobs(jobs: usize) -> Result<usize, LimitError> {
    match jobs {
        0 => Err(LimitError::Zero),
        n if n > MAX_JOBS => Err(LimitError::TooLarge(n)),
        n => Ok(n.min(RETRIES as usize * MAX_JOBS)),
    }
}
````
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-doc.md -->
#### Before

```
# check_jobs

<!-- docgen:doc crate=core-a name=limits::check_jobs -->
<!-- /docgen:doc -->
```

#### After

````
# check_jobs

<!-- docgen:doc crate=core-a name=limits::check_jobs -->
Checks that jobs is between 1 and `MAX_JOBS`.

```rust
assert_eq!(check_jobs(2), Ok(2));
```
<!-- /docgen:doc -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

With no `name=`, the marker shows the crate doc. Headings move down two levels, code blocks with no language are `rust` blocks with no hidden lines, and an intra-doc link is its text, or a docs.rs link for a published crate (see below):

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/core-a/src/lib.rs symbol=crate raw=true -->
```rust
//! The core of the fixture app.
//!
//! # Limits
//!
//! The app runs at most [`limits::MAX_JOBS`] jobs at once, and each job has a
//! timeout.
//!
//! ## Timeouts
//!
//! A job that runs past its timeout stops.
//!
//! # Other
//!
//! Not copied.
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-doc-crate.md -->
#### Before

```
<!-- docgen:doc crate=core-a section=Limits -->
<!-- /docgen:doc -->

<!-- docgen:doc crate=core-a name=net -->
<!-- /docgen:doc -->
```

#### After

```
<!-- docgen:doc crate=core-a section=Limits -->
The app runs at most `limits::MAX_JOBS` jobs at once, and each job has a
timeout.

#### Timeouts

A job that runs past its timeout stops.
<!-- /docgen:doc -->

<!-- docgen:doc crate=core-a name=net -->
Networking.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

A crate that is published to crates.io, which means no `publish = false` in its `Cargo.toml`, has its intra-doc links turned into docs.rs links when they lead to a public item. docgen builds the URL from the name, the version and the path of the item, and does not fetch it. Links to private items, items of other crates and `Self` stay text.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/err-store/src/store.rs symbol=Store::open raw=true -->
```rust
/// Opens the store at `path`.
///
/// # Errors
///
/// Fails with [`Error::Locked`] when another process holds the lock.
pub fn open(path: &str) -> Result<Self> {
    let _ = path;
    Err(Error::Locked)
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-doc-links.md -->
#### Before

```
<!-- docgen:doc crate=err-store name=store::Store::open -->
<!-- /docgen:doc -->

<!-- docgen:doc crate=err-store name=store::Store::CAPACITY -->
<!-- /docgen:doc -->
```

#### After

```
<!-- docgen:doc crate=err-store name=store::Store::open -->
Opens the store at `path`.

### Errors

Fails with [`Error::Locked`](https://docs.rs/err-store/latest/err_store/error/enum.Error.html#variant.Locked) when another process holds the lock.
<!-- /docgen:doc -->

<!-- docgen:doc crate=err-store name=store::Store::CAPACITY -->
The most values that a store holds, as set by [`MAX_KEYS`](https://docs.rs/err-store/latest/err_store/constant.MAX_KEYS.html).
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

For the URL of each kind of item, see [Rust links](../reference/markers.md#rust-links).

### Fields and variants

`name=` also takes a member of a type: `Type::field` for a field of a struct, `Type::Variant` for a variant of an enum, and `Type::Variant::field` for a field of a variant. A tuple field has its index as its name, such as `Port::0`.

#### A struct field

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/cfg-app/src/server.rs symbol=Server raw=true -->
```rust
/// The settings of a server.
#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub struct Server {
    /// The host name to listen on.
    pub host: String,
    /// The port to listen on.
    pub port: u16,
    /// How long a request can take. 0 means no limit.
    pub request_timeout: Duration,
    /// The most connections at once, in one number | or two.
    #[serde(rename = "max-conns")]
    pub max_connections: usize,
    /// The TLS settings.
    pub tls: Tls,
    /// Extra response headers.
    #[serde(default)]
    pub headers: Vec<String>,
    /// How many times a failed request is tried again.
    #[serde(default = "default_retries")]
    pub retries: u32,
    /// The log file, if any. By default there is none.
    pub log_file: Option<String>,
    /// A value that the server fills in.
    #[serde(skip)]
    pub cache: Vec<u8>,
    note: String,
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-doc-field.md -->
#### Before

```
# Port

<!-- docgen:doc crate=cfg-app name=server::Server::port -->
<!-- /docgen:doc -->
```

#### After

```
# Port

<!-- docgen:doc crate=cfg-app name=server::Server::port -->
The port to listen on.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

#### An enum variant and a field of it

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/core-a/src/errors.rs symbol=Error raw=true -->
```rust
/// An error of the app.
#[derive(Debug, thiserror::Error)]
pub enum Error {
    /// A file could not be read.
    #[error("read {path}: {source}")]
    Read {
        /// The path of the file.
        path: String,
        source: std::io::Error,
    },
    /// A number in the config is not valid. The line holds the number.
    #[error("line {line}: bad number")]
    Number {
        line: usize,
        #[source]
        cause: ParseIntError,
    },
    /// The job count is out of range.
    #[error(transparent)]
    Limit(#[from] crate::limits::LimitError),
    /// The app has no jobs | none at all.
    #[error("no jobs")]
    NoJobs,
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-doc-variant.md -->
#### Before

```
# Read

<!-- docgen:doc crate=core-a name=errors::Error::Read -->
<!-- /docgen:doc -->
```

#### After

```
# Read

<!-- docgen:doc crate=core-a name=errors::Error::Read -->
A file could not be read.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-doc-variant-field.md -->
#### Before

```
# Path

<!-- docgen:doc crate=core-a name=errors::Error::Read::path -->
<!-- /docgen:doc -->
```

#### After

```
# Path

<!-- docgen:doc crate=core-a name=errors::Error::Read::path -->
The path of the file.
<!-- /docgen:doc -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

A name with no such field or variant is an error that lists the fields or the variants of the type. A name of both an associated item and a member, such as a method `new` and a field `new`, is an error that names both.
