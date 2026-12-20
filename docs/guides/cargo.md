# Show Cargo values and crates

Put a version, a toolchain, the features of a crate or the crates of a workspace in a page, so that the page changes when `Cargo.toml` does. These markers need a Cargo workspace in the module directory, and `crate=` and the crate table need `cargo` on the `PATH`.

## A manifest value

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/Cargo.toml symbol=workspace.package -->
```toml
[workspace.package]
version = "0.3.0"
edition = "2021"
rust-version = "1.85"
license = "MIT"
description = "A fixture workspace"
authors = ["Docgen Fixture"]
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/cargo-b-core/Cargo.toml symbol=package -->
```toml
[package]
name = "cargo-b-core"
version.workspace = true
edition.workspace = true
rust-version.workspace = true
license.workspace = true
description = "Core of the cargo marker fixture"
publish = false
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/rust/rust-toolchain.toml -->
```toml
[toolchain]
channel = "stable"
components = ["rustfmt", "clippy"]
profile = "minimal"
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-cargo.md -->
#### Before

```
- Version: <!-- docgen:cargo field=workspace.package.version --><!-- /docgen:cargo -->
- Minimum Rust: <!-- docgen:cargo field=package.rust-version crate=cargo-b-core --><!-- /docgen:cargo -->
- Version of the core crate: <!-- docgen:cargo field=package.version crate=cargo-b-core code=false --><!-- /docgen:cargo -->
- Channel: <!-- docgen:cargo field=toolchain.channel file=rust-toolchain.toml --><!-- /docgen:cargo -->
- Components: <!-- docgen:cargo field=toolchain.components file=rust-toolchain.toml --><!-- /docgen:cargo -->
```

#### After

```
- Version: <!-- docgen:cargo field=workspace.package.version -->`0.3.0`<!-- /docgen:cargo -->
- Minimum Rust: <!-- docgen:cargo field=package.rust-version crate=cargo-b-core -->`1.85`<!-- /docgen:cargo -->
- Version of the core crate: <!-- docgen:cargo field=package.version crate=cargo-b-core code=false -->0.3.0<!-- /docgen:cargo -->
- Channel: <!-- docgen:cargo field=toolchain.channel file=rust-toolchain.toml -->`stable`<!-- /docgen:cargo -->
- Components: <!-- docgen:cargo field=toolchain.components file=rust-toolchain.toml -->`rustfmt, clippy`<!-- /docgen:cargo -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

`field=` is a dotted key path. Without `crate=` or `file=`, the marker reads the `Cargo.toml` in the module directory, so a virtual workspace uses `workspace.package.version`. `crate=` reads the `Cargo.toml` of a package of the workspace. `file=` reads any TOML file in the repository, such as `rust-toolchain.toml`.

A key that a crate sets to `workspace = true`, such as `version.workspace = true`, has the value from `[workspace.package]`. A dependency that a crate sets to `workspace = true` has the keys from `[workspace.dependencies]`. An array shows as its items with commas, a table is an error, and so are a missing file and a missing key. With `code=false`, the value has no backticks.

## The features of a crate

<!-- site:editor -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-cargo-features.md -->
#### Before

```
<!-- docgen:cargo field=features crate=cargo-b-core -->
<!-- /docgen:cargo -->
```

#### After

```
<!-- docgen:cargo field=features crate=cargo-b-core -->
| Feature | Default | Enables |
|---|---|---|
| `checked` |  | `dep:limits`, `strict` |
| `fast` | yes |  |
| `strict` |  | `fast` |
<!-- /docgen:cargo -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

`field=features` with `crate=` is a table of the features in name order. Default has `yes` for a feature that the `default` feature enables. A crate with no features is an error.

When the `features` settings or `features=` on the marker enable something, the table has an Enabled column with `yes` for each feature that a cargo command of the marker enables, with the features that those enable in the same crate:

<!-- site:editor -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-features-table.md -->
#### Before

```
<!-- docgen:cargo field=features crate=feat-gate features=big nodefaultfeatures=true -->
<!-- /docgen:cargo -->
```

#### After

```
<!-- docgen:cargo field=features crate=feat-gate features=big nodefaultfeatures=true -->
| Feature | Default | Enabled | Enables |
|---|---|---|---|
| `big` |  | yes | `small` |
| `extra` |  |  |  |
| `small` | yes | yes |  |
<!-- /docgen:cargo -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

## The crates of a workspace

<!-- site:editor -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-crates.md -->
#### Before

```
<!-- docgen:crates -->
<!-- /docgen:crates -->
```

#### After

```
<!-- docgen:crates -->
| Crate | Path | Kind | Version | Depends on | Description |
|---|---|---|---|---|---|
| `cargo-b-cli` | `crates/cargo-b-cli` | bin | 0.3.0 | `cargo-b-core` |  |
| `cargo-b-core` | `crates/cargo-b-core` | lib | 0.3.0 | `limits` | Core of the cargo marker fixture |
| `cfg-app` | `crates/cfg-app` | lib | 0.1.0 |  | Config structs for the docgen:config tests. |
| `core-a` | `crates/core-a` | lib | 0.1.0 |  | The core of the fixture app. |
| `core-a-bin` | `crates/core-a-bin` | bin | 0.1.0 |  | A fixture workspace |
| `err-store` | `crates/err-store` | lib | 0.4.2 |  | A store that returns errors, for the Returned by column and docs.rs links. |
| `feat-gate` | `crates/feat-gate` | lib | 0.1.0 |  | Limits that depend on the Cargo features of the crate. |
| `limits` | `crates/limits` | lib | 0.1.0 |  | Limits of the fixture. |
| `run-c` | `crates/run-c` | lib, bin | 0.1.0 |  | Helpers to run and to test. |
| `run-c-broken` | `crates/run-c-broken` | lib | 0.1.0 |  | A crate whose doctest fails. |
| `states-door` | `crates/states-door` | lib | 0.1.0 |  | A door whose state is the variant of an enum, for docgen:states. |
| `states-lamp` | `crates/states-lamp` | lib | 0.1.0 |  | A lamp with a timer, for docgen:states. |
| `states-odd` | `crates/states-odd` | lib | 0.1.0 |  | Machines that docgen:states records in part or not at all. |
| `tool` | `crates/tool` | bin | 0.2.0 | `limits` |  |
<!-- /docgen:crates -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

Each row is a crate with its path, kind, version, the crates of the workspace that it depends on, and its description, in name order. The description is the `description` of its `Cargo.toml`, with `description.workspace = true` taking the workspace value, or else the first line of the `//!` doc comment of its crate root. `kind=` keeps one kind of crate, `match=` keeps the names that a glob matches, and `deps=` picks the dependencies in the Depends on column: `normal`, `dev`, `build` or `all`.

<!-- site:editor -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-crates-filter.md -->
#### Before

```
<!-- docgen:crates kind=bin deps=all -->
<!-- /docgen:crates -->
```

#### After

```
<!-- docgen:crates kind=bin deps=all -->
| Crate | Path | Kind | Version | Depends on | Description |
|---|---|---|---|---|---|
| `cargo-b-cli` | `crates/cargo-b-cli` | bin | 0.3.0 | `cargo-b-core`, `limits` (dev) |  |
| `core-a-bin` | `crates/core-a-bin` | bin | 0.1.0 |  | A fixture workspace |
| `run-c` | `crates/run-c` | lib, bin | 0.1.0 |  | Helpers to run and to test. |
| `tool` | `crates/tool` | bin | 0.2.0 | `limits` |  |
<!-- /docgen:crates -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

To drop built-in columns, name them in `hide=`, separated by commas: `path`, `kind`, `version`, `depends` (or `depends-on`) and `description`, in any case. The `Crate` column cannot be hidden, and an unknown name, `crate` or a name given twice is an error that lists the valid names. This is the way to leave out a column that holds nothing, such as Version in a workspace whose manifests all set version `0.0.0` because the versions come from git tags. The table is unchanged with no `hide=`. This one shows the crates with no Path and Version columns.

<!-- site:editor -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-crates-hide.md -->
#### Before

```
<!-- docgen:crates match=cargo-b-* hide=version,path -->
<!-- /docgen:crates -->
```

#### After

```
<!-- docgen:crates match=cargo-b-* hide=version,path -->
| Crate | Kind | Depends on | Description |
|---|---|---|---|
| `cargo-b-cli` | bin | `cargo-b-core` |  |
| `cargo-b-core` | lib | `limits` | Core of the cargo marker fixture |
<!-- /docgen:crates -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

To show a key of `[package.metadata]`, such as an owner or a support tier, add a column for it with `columns=`. Write each key as `metadata.` and the dotted path, and docgen adds a column after Description, headed with the last key. A crate without the key has an empty cell, an array of strings is joined with commas, and a table is an error. `[workspace.metadata]` is not inherited.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/cargo-b-core/Cargo.toml symbol=package.metadata.fixture -->
```toml
[package.metadata.fixture]
owner = "platform"
stable = true
level = 3
tags = ["core", "config"]

[package.metadata.fixture.docs]
tier = "gold"
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust page=docs/guide-crates-columns.md -->
#### Before

```
<!-- docgen:crates match=cargo-b-* columns=metadata.fixture.owner,metadata.fixture.stable,metadata.fixture.level,metadata.fixture.tags,metadata.fixture.docs.tier -->
<!-- /docgen:crates -->
```

#### After

```
<!-- docgen:crates match=cargo-b-* columns=metadata.fixture.owner,metadata.fixture.stable,metadata.fixture.level,metadata.fixture.tags,metadata.fixture.docs.tier -->
| Crate | Path | Kind | Version | Depends on | Description | owner | stable | level | tags | tier |
|---|---|---|---|---|---|---|---|---|---|---|
| `cargo-b-cli` | `crates/cargo-b-cli` | bin | 0.3.0 | `cargo-b-core` |  | tools | false | 1.5 |  |  |
| `cargo-b-core` | `crates/cargo-b-core` | lib | 0.3.0 | `limits` | Core of the cargo marker fixture | platform | true | 3 | core, config | gold |
<!-- /docgen:crates -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

For details, see [`docgen:cargo`](../reference/markers.md#docgencargo) and [`docgen:crates`](../reference/markers.md#docgencrates).
