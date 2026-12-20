// Command docgen fills the generated parts of the Markdown pages of a
// repository from the code of a Go module. Each Markdown file of the repository
// is a page. An argument or the docs setting narrows the scan to one directory.
// A scan skips testdata, vendor, node_modules, directories whose names start
// with a dot or an underscore, Cargo target directories, paths that git ignores,
// and anything that is not a regular file, such as a symlink. A Cargo target
// directory is a directory named target next to a Cargo.toml, and a directory of
// any name that holds the CACHEDIR.TAG that cargo writes; a directory named
// target with neither is scanned. A directory named by the argument or the docs
// setting is scanned also when git ignores it, and a `.gitignore` below it applies.
// Each generated part has an open and a close comment:
//
//	<!-- docgen:const pkg=client name=DefaultTimeout --><!-- /docgen:const -->
//
// docgen writes the body between the two comments. Prose stays outside the
// markers and docgen does not change it.
//
// Usage:
//
//	docgen update [directory]
//	docgen check [directory]
//
// update rewrites the body of every marker. check rewrites nothing, lists each
// marker whose body differs from what update writes, each region, diagram,
// variable and repository that no marker uses, and each link that reaches nothing, and exits 1 when there
// is one. Both exit 1 on an error, for example a marker with the name of a
// type that does not exist. update writes nothing unless every marker of every
// page succeeds. check lists stale markers and errors together. Package paths are relative to the module
// ("client", "transport/tcp/session"; "." is the root package of the module).
//
// The repository root is the nearest directory at or above the working directory
// with a `.docgen.yaml` file or a `.git` entry, or else the working directory.
//
// A `.docgen.yaml` at the repository root holds the settings, so that each run
// uses the same values:
//
//	docs: documentation
//	module: v2
//	tags: integration,linux
//	jobs: 4
//	timeout: 30m
//	features: serde,core-a/strict
//	vars:
//	  version: v1.2.3
//
// The `DOCGEN_` variables, such as `DOCGEN_DOCS`, override the file,
// and the directory argument and the flags `-module`, `-tags`, `-jobs`, `-timeout`, `-features`,
// `-all-features` and `-no-default-features` override both. The argument is relative to the working directory. `-config` names
// another file, with the extension .yaml or .yml. An unknown key is an error.
//
//   - `tags` applies to each go command, each package load and the build
//     constraints of a package outside the module. A tag has letters, digits,
//     `_` and `.`. A `-tags` in `GOFLAGS` also applies.
//   - `jobs` is the `-p` of each go command. 0 adds no `-p`. The limits are on the
//     page Configuration of the documentation.
//   - `timeout` limits each command that docgen runs: an example, an `exec=`,
//     `cmd=`, `bin=` or `example=` program, the tests that read a Go or Rust
//     value, the tests that record states, a doctest, a cargo command and a
//     download of the warm-up. It is a Go duration, such as `10m`, `90s` or
//     `1h30m`, and the default is `10m`. 0 sets no limit; a value below 0 or
//     that is not a duration is an error. A command that the limit stops fails
//     with `stopped after the 10m0s timeout; raise timeout in .docgen.yaml or
//     with -timeout (0 for no limit)`, with the command before it, and an
//     interrupt keeps its own error. A build or a run of a tool for
//     `docgen:usage` and `docgen:configulator`, and `go env GOFLAGS`, get half
//     of it, 5 minutes by default, and the tests that record the states of a Go
//     package get twice it, 20 minutes by default. Nested `docgen:docgen` and
//     `repo=` runs use the value of the outer run.
//   - `depth` limits nested `docgen:docgen` markers. The default is 1, so a marker
//     in a page of the repository works and a marker in a page of its `root` is an
//     error. The value is at most 8, and 0 makes each such marker an error. Only
//     the outermost value counts.
//   - `print` applies to a marker with no `print=`: `go`, the default, `raw`,
//     `config`, `display` or `debug`. With `raw`, a marker with no `print=` runs
//     no code. Each language uses the values that it has: `go` and `config` are
//     Go values, so a Rust marker with no `print=` prints its default, and
//     `display` and `debug` are Rust values, so a Go marker with no `print=` uses
//     the `go` rule. `raw` applies to both. A `print=` of a marker always wins.
//   - `features` is a list of Cargo features, separated by commas or white space, that
//     each cargo command of a Rust marker enables. An entry is a feature, such as
//     `serde`, or `crate/feature`, such as `core-a/strict`. See Rust crates.
//   - `all-features` and `no-default-features` are `true` or `false`, and the
//     defaults are `false`. They add `--all-features` and `--no-default-features`
//     to each cargo command.
//   - `vars` holds the values of the `docgen:var` and `docgen:text` markers. Only
//     the file sets it. A key has letters, digits, `_` and `-`.
//   - `repos` names the other repositories that markers with `repo=` read. Only
//     the file sets it. See Remote repositories.
//   - `offline` is `true` or `false`, and the default is `false`. With `true`, the
//     repositories of `repos` come from the cache alone, and docgen does not download
//     the Go modules and Cargo crates for `exec=` markers. `DOCGEN_OFFLINE=1` and
//     `-offline` set it too. See Remote repositories.
//
// `check -diff` prints a unified diff of each stale page and generated file to
// standard output, in path order, so `docgen check -diff | patch -p0` at the root
// applies it. All other output goes to standard error. The flag goes before the
// directory argument.
//
// The module is the directory of the Go module with the code of the markers,
// relative to the repository root. The default is the root itself. The import
// path comes from the `go.mod` of that directory, and a directory below it with
// a `go.mod` of its own is in another module.
//
// # docgen:output
//
// The output of a program, a command or an Example, or the checked code of a
// Rust doctest.
//
//	docgen:output cmd=<dir> [exit=<n>] [empty=<bool>] [code=<language|false>] [repo=<name>]
//	docgen:output exec="<command>" [exit=<n>] [empty=<bool>] [code=<language|false>] [repo=<name>]
//	docgen:output test=<pkg>.<ExampleName> [empty=<bool>] [code=<language|false>] [repo=<name>]
//	docgen:output crate=<package> example=<name> [args="<args>"] [exit=<n>] [empty=<bool>] [code=<language|false>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//	docgen:output crate=<package> bin=<name> [args="<args>"] [exit=<n>] [empty=<bool>] [code=<language|false>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//	docgen:output crate=<package> doctest=<path::item> [empty=<bool>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// The arguments:
//
//   - `cmd=` is the standard output of `go run` on the Go program in that
//     directory, relative to the repository root, from its nearest `go.mod`.
//   - `exec=` is the standard output of a shell command, run with `sh -c` in the
//     repository root. A nonzero exit status is an error. When a page has an
//     `exec=` marker, docgen first runs `go mod download` in the Go module and
//     `cargo fetch --locked` in the Cargo workspace, once for the run, so that a
//     command that builds or runs code does not print `go: downloading` lines
//     of a cold cache, which `exit=` would show. The `offline` setting skips
//     this, and a download that fails is a warning on standard error.
//   - `test=` is the expected output of an Example function, as written in its
//     `// Output:` comment. `go test` fails when the real output differs, so the
//     page cannot hold wrong output. Give the package and the function, such as
//     `test=machine.ExampleLamp`. `test=machine.Example` is the Example of the
//     package itself.
//
// The output must be the same on each run, or check fails.
//
// The output is a code block by default, with the info string `text`. `code=`
// sets how the page shows it, with the same meaning as in `docgen:text`:
//
//   - With no `code=`, the output is a block of `text`.
//   - `code=<language>` is a block with that info string, such as `code=json` or
//     `code=console`. The value is the info string as written, and an empty value
//     is an error.
//   - `code=false` inserts the output as Markdown, between the open and the close
//     tag, with no code block. The body ends with one line ending, however many
//     the output ends with, like the body of a code block. Then the output is
//     text of the page: a heading in it has an anchor of the page, and `check`
//     reports a broken link or anchor in it as in text that a person wrote. The
//     output of a program that prints a table gives a table.
//
// `code=` works for `cmd=`, `exec=`, `test=`, `example=` and `bin=`, and with
// `exit=` the combined output follows the same rule. `doctest=` shows Rust code,
// always in a `rust` block, so `code=` with it is an error. `docgen:usage` has no
// `code=`.
//
// Unfenced output, with `code=false`, must not be able to change the page
// around it. Output outside code that holds a comment in the form of a docgen
// marker, such as `<!-- docgen:const ... -->`, a close tag such as
// `<!-- /docgen:output -->`, or a region mark (`<!-- docgen:region name -->`,
// `<!-- docgen:end -->`) is an error that names the comment. So is an HTML comment that has no `-->`, since it would
// hide the rest of the page, including the close tag. An ordinary closed comment
// is allowed. A marker in a code block or a code span of the output is text, and
// is allowed. With `empty=true`, empty or blank output leaves nothing between the
// tags. `check` compares the body like that of any marker.
//
// Output with nothing in it, or only white space, is an error, so that a block
// never ships empty by mistake. The error names the marker, states that the
// command printed nothing on stdout, and holds what it wrote to standard error.
// This covers `cmd=`, `exec=`, `test=` (an Example with an empty `// Output:`
// comment), `example=`, `bin=` and `doctest=` (a doctest with no code), and
// `docgen:usage`. A command such as `cd dir && tool; true` that fails and
// writes only to standard error is the usual cause. These two arguments change
// the rules:
//
//   - `empty=true` allows empty output, and the block is then empty. It does not
//     require empty output: output that is not empty is shown as usual. The
//     default is `empty=false`.
//   - `exit=<n>` goes with `cmd=`, `exec=`, `example=` and `bin=`. `n` is a whole
//     number from 0 to 255, with no sign and no leading zero. The command must
//     end with exactly that exit status, and any other status, 0 included, is an
//     error that names the expected and the actual status and shows the output.
//     `exit=0` is allowed: it requires success and gives the combined output. With
//     `exit=`, the block holds the standard output and the standard error
//     together, in the order the program wrote them, since both go through one
//     pipe as a terminal shows them. Without `exit=`, a nonzero exit status is an
//     error and the block holds the standard output only. A program that a
//     signal ended is an error with `exit=` too. The empty rule applies to the
//     combined output. `exit=` with `test=`, `doctest=` or `docgen:usage` is an
//     error.
//
// A marker with `crate=` is for Rust (see Rust crates). A marker with `crate=`
// and any of `cmd=`, `exec=`, `test=` or `pkg=` is an error, and so is one with
// `example=`, `bin=`, `doctest=` or `args=` and no `crate=`. It has exactly one
// of these:
//
//   - `example=` is the standard output of the example of that name of the
//     package, in a block of text. docgen builds it with `cargo build --locked
//     --example` and runs it in the directory of the Cargo workspace. A nonzero
//     exit status is an error that holds the standard error of the example,
//     unless `exit=` allows that status. An example that the
//     package does not have is an error that lists the examples that it has.
//   - `bin=` is the same for a binary target of the package, built with `cargo
//     build --locked --bin`.
//   - `args=` goes with `example=` or `bin=` and holds the arguments of the
//     program, split on white space. A part in double quotes is one argument,
//     also with spaces. `args=` with `doctest=` is an error.
//   - `doctest=` is the code of the doctests in the doc comment of an item, as
//     one Rust code block for each doctest, in the order of the file. Give the
//     path of the item in the crate as rustdoc names it, such as `double`,
//     `shapes::area` or `Counter::next`, with no leading `crate::`. A crate name
//     or `crate` alone is the doc comment of the crate itself. rustdoc hides the
//     lines that start with `# ` and a line that is only `#`, and the code block
//     has none of them, and `##` shows as `#`. Rust has no output to compare, so
//     the page shows code and not output. The markers of one crate run in one
//     `cargo test --locked --doc`, and update and check fail when a doctest
//     fails to compile or fails when it runs, so a page cannot show a broken
//     example. A doctest with `no_run` only compiles, and one with
//     `compile_fail` must not compile. A doctest with `ignore` is an error, as
//     nothing checks it. An item with no doctest is an error that lists the
//     items that have one, and so is a crate with no library. The code is read
//     from `///`, `//!` and `/** */` comments; a doc comment from a `#[doc]`
//     attribute or a macro is an error.
//
// With `repo=`, the marker runs in the checkout of that entry of the `repos`
// setting (see Remote repositories): `cmd=` is a directory of that repository,
// `exec=` runs in its root, `test=` names a package of its module and `crate=` a
// package of its Cargo workspace. A command must not write to the checkout, which
// later runs share.
//
// # docgen:code
//
// An excerpt of a file of the repository.
//
//	docgen:code file=<repo path> symbol=<Name> [repo=<name>]
//	docgen:code file=<repo path> region=<name> [repo=<name>]
//	docgen:code file=<repo path> lines=<a>-<b> [repo=<name>]
//	docgen:code file=<repo path> [repo=<name>]
//
// The arguments:
//
//   - `symbol=` in a Go file is one func, method (`Type.Method`), type, or const or
//     var block, with no doc comment. An Example has no output comment.
//   - `symbol=` in a YAML file is the block of the key at a dotted path, such as
//     `jobs.test` of a workflow. A last segment `key[A:B]` is the items of the list
//     at `key` from the item with name `A` to the item with name `B`, and `key[A]`
//     is the one item `A`.
//   - `symbol=` in a JSON or TOML file uses the same path form. In JSON the
//     excerpt is `"key": value`. In TOML it is a key with its value, or a table
//     `[a.b]` with its keys and sub-tables, and `key[A]` is an item of the array
//     of tables `[[key]]`. An item is found by its `name` key, or by a number,
//     its index from 0. `\.` is a dot in a key.
//   - `symbol=` in a C or header file is a `#define`, a function definition or a
//     `typedef`, by name, as whole lines with no comment above. `symbol="struct
//     Tag"`, `"union Tag"` or `"enum Tag"` is the definition of a tagged type, with
//     its body. A bare name never matches a tag: `struct foo {...};` is `struct
//     foo`, and `typedef struct foo foo;` is `foo`. `typedef struct foo {...}
//     foo_t;` is both `struct foo` and `foo_t`. A name with more than one
//     definition, such as one per `#ifdef` branch, is an error, and so is a
//     definition that shares a line with other code. Only top-level definitions
//     are found.
//   - `symbol=` in a Rust file is one item of the file, as whole lines from its
//     first attribute to its last token, with no doc comment. See Rust symbols.
//   - `region=` is the lines between the line `docgen:region <name>` and the next
//     line `docgen:end`. Each mark is the whole line apart from comment syntax. In
//     a page, a mark in code or in a marker body is text. Other excerpts of the
//     file leave out those two lines.
//   - `lines=` is those lines of the file. For a Go file the lines must hold whole
//     declarations or statements. When the file changes, check and update fail.
//     The error holds the new range when the old excerpt moved, and otherwise
//     states that the range is out of date. A range past the last line is an
//     error.
//   - With none of these, the excerpt is the whole file.
//   - `raw=true`, with `symbol=`, `lines=` or the whole file, keeps the text of the
//     file: doc comments, region marks and the output comment of an Example.
//     `symbol=package` in a Go file is then the package clause with its doc comment.
//     In a Rust file the lines of an item start at its first doc comment or
//     attribute, and `symbol=crate` is the lines of the `//!` comments and
//     `#![doc]` attributes of the file, the crate or module doc, which is an error
//     with no `raw=true`. Any other value is an error.
//
// An excerpt with no text is an error.
//
// On a scanned page, the excerpt is the text that update writes to that page. An
// excerpt of the page of its own marker is an error, and so are excerpts that do
// not settle in 8 passes.
//
// With `repo=`, `file=` is a path of the repository of that entry of the `repos`
// setting, at its ref, and each form above works the same (see Remote
// repositories). check reports the unused regions of this repository only.
//
// # Rust symbols
//
// `symbol=` in a Rust file reads the one file, not a crate, so the file can be
// in no crate and `file=` is a path of the repository, as for any excerpt. The
// syn helper that `crate=` uses reads the file alone: a `mod name;` is not
// followed, and a file that does not parse is an error with the place of the
// error. The helper is built once with `cargo`, and no Cargo workspace is read.
//
// An excerpt is whole lines of the file, from the first attribute of the item,
// such as `#[derive]` or `#[cfg]`, to its last token. A doc comment of the item,
// `///` or `#[doc = "..."]`, and the `//!` comments inside an inline module are
// not in it, and `raw=true` keeps them. A comment with `//` between the
// attributes stays. An item of an impl, a trait or an inline module loses the
// indent that its lines share. The names of `symbol=` are:
//
//   - `name` is a `fn`, `struct`, `enum`, `union`, `trait`, `type`, `const`,
//     `static`, `macro_rules!` macro or inline `mod` of the top level of the
//     file, and `a::b` is such an item of the inline modules `a` and `a::b`: a
//     name starts at the root of the file. A `mod name;` with no body is the line
//     of the declaration.
//   - `Type::name` is an associated `fn`, `const` or `type` of an impl of `Type`,
//     with or without a trait, and `Trait::name` is an item of the `trait`
//     definition. In a module, `a::Type::name` and `a::Trait::name`.
//   - `<Type as Trait>::name` is an item of an impl of `Trait` for `Type`.
//   - `impl Type` and `impl Trait for Type` are an impl block with its items. A
//     negative impl is `impl !Trait for Type`. An impl block in an inline module
//     has the same name as at the top level.
//   - `crate`, with `raw=true`, is the `//!` comments and `#![doc]` attributes of
//     the file, which are the crate doc in `lib.rs` and the module doc in another
//     file, as `symbol=package raw=true` is for Go. With no `raw=true` it is an
//     error, and so is a file with no such comment.
//
// A type and a trait are written as in the file, or with no generic arguments,
// and a trait also by its last segment alone: `impl Display for Port` selects
// `impl std::fmt::Display for Port<u8>`, and `Port::new` selects the `new` of
// `impl<T> Port<T>`. Spaces do not matter. A field and an enum variant have no
// name. A name that selects more than one item is an error that lists each item
// with its line and its `#[cfg]`. This is a name in two impls, two items with
// different `#[cfg]`, or two impls of one trait for the same type with different
// generic arguments. Where the items have different full spellings, such as
// `<Port<u8> as Shape>::area`, the error lists them and one is the `symbol=`. Items that
// have the same spelling, such as `fn f` under `#[cfg(unix)]` and under
// `#[cfg(windows)]`, are an error that suggests `region=`. A name of no item is
// an error that lists the names of the file.
//
// # docgen:config
//
// A table of the fields of a struct type, with the columns Field, Type, Default
// and Description.
//
//	docgen:config pkg=<path> type=<Config> [print=<go|raw|config|name|verb>] [repo=<name>]
//
// `type=` is a struct type of the package, exported or not. It can also be an
// alias or a defined type of a struct type, or of an instance of a generic
// struct type, such as `type Small = Gen[int]`.
//
// The rows:
//
//   - Each exported field is one row, in source order.
//   - An embedded field with an exported type name, such as `Timing` or
//     `*url.URL`, is one row. The type name is the field name.
//   - An unexported field has no row.
//   - An embedded field with an unexported type name has no row.
//   - The fields of an embedded struct have no rows.
//
// The Field column holds the field name. The Type column holds the field type
// as it is in Go source in the package of the marker:
//
//   - A type of another package has the package name, such as `time.Duration`
//     or `map[string]*url.URL`.
//   - Pointers, slices, maps, channels, funcs, struct types with their tags and
//     instances of generic types, such as `q.G[string]`, are as in Go source.
//   - An alias is the alias name.
//   - A cgo type has the prefix `C.`, such as `C.int`.
//
// The Description column holds the doc comment of the field:
//
//   - With no doc comment, it holds the trailing comment. With neither, it is
//     empty.
//   - Each name in one declaration, such as `A, B int // The limits.`, has
//     that comment.
//   - For an alias or a defined type of a struct, the comments come from the
//     declaration of that struct, also in another package.
//   - Line breaks and blank lines become spaces.
//   - A `|` becomes `\|`. Other text, such as HTML, backticks and doc links,
//     stays as written, so Markdown renders it.
//
// The Default column holds each default of the field as written in the code,
// with its value in parentheses. Two or more defaults are joined with "or", in
// the order of file names and lines. A default written the same way twice is
// there once. A field with no default has one of these:
//
//   - "not machine-readable; see the description", when the field doc has a
//     phrase from the list below.
//   - "zero value", when it does not.
//
// The phrases match in any case and across a line break: `0 means`, `nil means`,
// `zero means`, `empty means`, `a zero <word> means`, `an empty <word> means`,
// `defaults to` and `by default`. Other text, such as "Zero value means" or
// "The default is", gives "zero value".
//
// docgen finds a default in the files of the package of `pkg=`. Files that end in
// `_test.go`, and the code of other packages, do not count. For a default that
// is set in another package, use `pkg=` of that package and an alias of the
// type there, such as `type Config = server.Config`.
//
// A default is the value V of an assignment `y = V` in this form:
//
//	if x == 0 {
//		y = V
//	}
//
// x and y are copies of the same field. A copy is one of these:
//
//   - The field itself, such as `c.Wait`, for any value of the struct type.
//   - A variable or field that gets a copy: `wait := c.Wait`, `wait = c.Wait`
//     or `var wait = c.Wait`.
//   - A field that gets a copy in a composite literal, such as `wait` in
//     `Lamp{wait: c.Wait}`. Then `l.wait` is a copy for any `Lamp` l.
//   - A parameter of a function or method of the package that gets a copy as
//     its argument, such as `n` of `func use(n int)` in `use(c.Wait)`.
//
// The forms of the test:
//
//   - The condition of an `if`, or a case of a `switch` with no tag.
//   - `x == Z` or `x <= Z`, where Z is `0`, `0.0`, `""`, `nil`, or a constant
//     with the value 0 or "".
//   - The `if` can have an init statement: `if x := c.Wait; x == 0`.
//   - The assignment can be in a nested `if` or block of the body.
//
// These do not count:
//
//   - The tests `0 == x`, `x < 1`, `!x`, `x == false`, `len(x) == 0` and
//     `x == 0 && y`.
//   - A `switch x` with a tag, and the `else` of an `if`.
//   - An assignment with `:=` or `+=`, with two or more targets, or in a `for`
//     or `range` loop or a func literal.
//
// `print=` sets the text of the value in parentheses, with the same choices as
// `docgen:const`. With no `print=`, the `print` setting applies. Its default is
// `go`.
//
//   - `go`: the value as `fmt.Sprint` prints it, with the String, Error, Format
//     and GoString methods of its type: `DefaultWait` (250ms). A literal, such as
//     `3`, has no value, unless its type has one of these methods: `80`
//     (port-80).
//   - `raw`: the underlying value, with no method: `DefaultWait` (250000000). A
//     literal has no value.
//   - `config`: the value as a config file holds it, as for `docgen:const`:
//     `SceneEvening` (evening) for a type with a MarshalText method,
//     `5 * time.Second` (5s) for a `time.Duration`, and `ModeFade` (1) for an
//     enum with a String method. A literal has no value, unless its type is
//     `time.Duration` or has a MarshalText method.
//   - `name`: the name of the one constant of the type with the value, as for
//     `docgen:const`: `LevelLow + 1` (LevelHigh), or `60 * time.Second`
//     (time.Minute). A literal has no value, and neither does a value with no
//     such constant.
//   - A fmt verb, such as `%x`: the value with that verb, also of a literal:
//     `DefaultColor` (ffaa00).
//
// A default that is not a constant, such as `hold` or `new(int)`, has no value
// with any `print=`. A value with the same text as its default, such as `-1`,
// has no parentheses. A value of a type with one of these methods, or with
// `config` of a type with a MarshalText method, comes from one `go test` run of
// the package, as for `docgen:const`.
//
// These are errors:
//
//   - `pkg=` with no package, or `type=` that is not a type of the package.
//   - A type that is not a struct, a generic type, or a struct with no row.
//   - An empty `print=`, or a value that is not `go`, `raw`, `config`, `name` or
//     one fmt verb.
//   - A verb that a default cannot use, such as `%d` for a string.
//   - With `config`, a MarshalText method that returns an error or panics.
//   - `print=name` when two constants of the type have the value.
//
// For a Rust crate, `crate=` takes the place of `pkg=`, and `type=` is a struct
// from the crate root (see Rust crates):
//
//	docgen:config crate=<package> type=<path> [print=<display|debug|raw|name|spec>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// The table has the columns Field, Type, Default and Description, as in Go. The
// struct has named fields and no generics, and it can be private. A struct is
// the only kind of `type=`: an alias, an enum, a tuple struct, a unit struct and
// a generic struct are errors.
//
// The rows:
//
//   - A field is a row when it is `pub`, in source order. When the struct
//     derives `Deserialize`, every field is a row, also a private one, since
//     serde reads it. A field with `pub(crate)` or another restriction counts
//     as private.
//   - A field with `#[serde(skip)]` or `#[serde(skip_deserializing)]` has no
//     row.
//   - A field of a struct type, also with `#[serde(flatten)]`, is one row, as
//     an embedded field is in Go. The fields of that struct have no rows, and
//     its type is not read.
//
// The Field column holds the name that a config file uses, and in Go it is the
// field name. That is the Rust name, unless serde renames it, in this order:
//
//   - `#[serde(rename = "name")]` on the field, or `rename(deserialize =
//     "name")`, which is the name for reading a file.
//   - `#[serde(rename_all = "case")]` on the struct, with the case
//     `lowercase`, `UPPERCASE`, `PascalCase`, `camelCase`, `snake_case`,
//     `SCREAMING_SNAKE_CASE`, `kebab-case` or `SCREAMING-KEBAB-CASE`. The
//     `deserialize` form of it applies as well. Any other case is an error.
//   - The name in the source, with no `r#`.
//
// A struct with no serde attribute has Rust names. docgen reads `#[serde]` on
// the struct and its fields, not what a `#[serde(with = ...)]` function or
// another crate does with a name.
//
// The Type column holds the field type as the source writes it, such as
// `Vec<String>` or `std::time::Duration`, with no change of its path. The
// Description column holds the doc comment of the field, joined as in Go: line
// breaks and blank lines become spaces, and a `|` becomes `\|`. Rust has no
// trailing comment, so a field with no doc comment has an empty description.
//
// The Default column holds the default of the field as the source writes it,
// then its value in parentheses, as in Go. A default has one of these sources,
// and the first that applies is the one:
//
//   - `#[serde(default = "path")]` on the field: the call `path()`. The path is
//     read in the module of the struct, as serde reads it.
//   - `#[serde(default)]` on the field: `Default::default()`, which is the
//     `Default` of the field type.
//   - `#[serde(default = "path")]` on the struct: the field of the value that
//     `path()` returns. The source of the field is not written.
//   - An `impl Default for Type` in any module of the crate, or `#[derive(Default)]`,
//     which `#[serde(default)]` on the struct uses as well: the field of
//     `Type::default()`. The source is the expression that the `default` fn
//     sets the field to, when its body is one struct literal such as `Self {
//     port: DEFAULT_PORT, .. }` or `Type { .. }`, and it is not written for a
//     derive, or for a body of another form, or a field that a `..base` fills.
//
// So a serde attribute on a field takes the place of the `Default` of the
// struct for that field, as it does when serde reads a file with no such key.
// A field with none of these sources has no default. Its cell is "not
// machine-readable; see the description" when the doc has a phrase of the Go
// list, and else "no default". Unlike Go, Rust has no zero value to name.
//
// Each value comes from the value test of the crate, which calls the default
// code, so the table holds what the code returns and not what a doc comment
// states. The test of one marker has one call for each field, so a default with a
// side effect runs once for each field. `print=` sets the text of the value
// with the choices of `docgen:const` for Rust:
//
//   - With no `print=`, the value prints with `Display`, or else `Debug`:
//     `localhost` for a `String`, and `1.5s` for a `Duration`. A value with
//     neither impl, such as a struct with no derive of `Debug`, has no value
//     and the cell holds only the source, or `Default::default()` when there is
//     none.
//   - `display` and `debug` use that impl, and a type with no such impl is an
//     error that holds the message of rustc.
//   - `raw` is the source as written, with no value and no code, for each field
//     with a written source. A field with none prints as it does with no
//     `print=`, so the value test still runs for it.
//   - `name` is the path from the crate root of the one const that has the type
//     of the field and its value, as `docgen:const` finds it, such as
//     `server::DEFAULT_PORT`. A field with no such const has no value, and two
//     such consts are an error.
//   - A format spec of one value, such as `{:#x}` or `{:?}`, applies to each
//     default, so it is an error for a field whose type cannot use it.
//
// The `print` setting applies as it does for `docgen:const`, and `features=`,
// `allfeatures=` and `nodefaultfeatures=` choose the Cargo features of the
// value test.
//
// A `Default` that panics is an error that holds the message of the panic and
// the field. The other markers of the run still print their values.
//
// These are errors of the Rust form:
//
//   - `crate=` with `pkg=`.
//   - An empty `print=`, or a value that is not `display`, `debug`, `raw`,
//     `name` or a format spec.
//   - A `type=` that names no item, or an item that is not a struct, a struct
//     with tuple fields or none, and a generic struct.
//   - A struct with no row: no `pub` field, and no derive of `Deserialize`.
//   - A `rename_all` that is not one of the cases above.
//   - A default with no code that compiles, such as a spec that the type cannot
//     use, or a `#[serde(default = "path")]` whose path names nothing.
//   - A default that panics.
//   - A struct in a module with a `#[cfg]` that is false in the test build.
//   - `print=name` when two consts of the type of a field have its value.
//
// With `repo=`, `pkg=` and `crate=` name a package of the module or the Cargo
// workspace of that entry of the `repos` setting (see Remote repositories).
//
// # docgen:configulator
//
// The reference table of a config type of [configulator]: each key, with its
// type, default, environment variable, flag and description.
//
//	docgen:configulator pkg=<path> type=<Config> [env=<prefix>] [envsep=<separator>] [flagsep=<separator>] [repo=<name>]
//
// For a Rust crate, `type=` is a struct with `#[derive(Config)]` of
// [configulator-rs]:
//
//	docgen:configulator crate=<package> type=<path> [env=<prefix>] [envsep=<separator>] [flagsep=<separator>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// The table is the one that `configulator --markdown` of configulator-cli
// prints, with no heading. docgen gets it from the markdown function of
// configulator-rs, on the fields that the derive of the type reports, in the
// value test of the crate (see Rust crates). So the table comes from the
// configulator-rs version of `Cargo.lock`. `env=`, `envsep=` and `flagsep=` are
// the `--env-prefix`, `--env-separator` and `--flag-separator` of
// configulator-cli, with the same defaults: no prefix, `_` and `.`. A
// `#[configulator(crate = "path")]` on the struct names a renamed crate.
//
// These are errors of the Rust form:
//
//   - `type=` that names no item, or an item that is not a struct.
//   - A struct with no `#[derive(Config)]`.
//   - A crate that does not build in test mode, with the message of rustc. The
//     test calls a hidden markdown function of configulator-rs, which versions
//     0.3.1 to 0.5.0 have.
//
// With `repo=`, `pkg=` and `crate=` name a package of the module or the Cargo
// workspace of that entry of the `repos` setting (see Remote repositories). A Go
// marker runs the configulator of the `go.mod` of that module.
//
// # docgen:const
//
// The value of a constant, or of a package-level var with a constant initial
// value, exported or not. It goes inline in a sentence.
//
//	docgen:const pkg=<path> name=<Name> [print=<go|raw|config|name|verb>] [code=false] [repo=<name>]
//
// `print=` sets how the value prints:
//
//   - `print=go` is the default. The value prints as `fmt.Sprint` prints it, with
//     the String, Error, Format and GoString methods of its type, so
//     `250 * time.Millisecond` is `250ms`, strings have no quotes and `1e6` is
//     `1e+06`.
//   - `print=raw` is the underlying value with no method, and runs no code: `4001`
//     for a port with a String method, `1` for an enum, and `1500000000` for a
//     `time.Duration` of 1.5s.
//   - `print=config` is the value as a config file holds it. For a type with a
//     MarshalText method of encoding.TextMarshaler, also on the pointer, it is
//     the text of that method. For `time.Duration`, it is the text of fmt, such
//     as `1.5s`. Any other value is as for `print=raw`: `1` for an enum with a
//     String method, and `1500000000` for a defined type of `time.Duration`,
//     such as `type Ticks time.Duration`, since goccy/go-yaml and configulator
//     parse text such as `5s` only for `time.Duration`. A MarshalText method
//     that returns an error or panics is an error.
//   - `print=name` is the name of the one constant of the type with the value,
//     from the package of the marker and then the package of the type. A
//     constant of the package of the type is exported and has the package name,
//     as in Go source: `time.Minute` for `60 * time.Second`.
//   - `print=%d`, or any other fmt verb, is the value with that verb.
//
// An empty value prints as `""`, and line endings in a value print as spaces. A
// verb that the value cannot use is an error. An integer too large for its default
// type prints its exact value. A type with a
// print method, or with `print=config` a type with a MarshalText method, runs
// in one `go test` for each package, so the tests of that package must compile.
//
// With `code=false`, the value has no backticks: 250ms in place of `250ms`. Any
// other value of `code=` is an error.
//
// For a Rust crate, `crate=` takes the place of `pkg=`, and `name=` is a path
// from the crate root (see Rust crates):
//
//	docgen:const crate=<package> name=<path> [print=<display|debug|raw|name|spec>] [code=false] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// `name=` is a `const`, a `static` that is not `mut`, or an associated const of
// an inherent impl, such as `limits::Port::HTTP`. Private items work too. The
// value comes from the value test of the crate, other than with `print=raw`:
//
//   - With no `print=`, the value prints with its `Display` impl, or else with
//     its `Debug` impl, so a `&str` has no quotes and a `Duration` of 1.5s is
//     `1.5s`.
//   - `print=display` and `print=debug` use that impl, as `{}` and `{:?}` do.
//   - `print=raw` is the expression as the source writes it, such as
//     `MAX_JOBS / 4`, and runs no code.
//   - `print=name` is the path from the crate root of the one other const with
//     the type of the item, as the source writes it, and the same value, such as
//     `limits::PORT_WEB`. The type must implement `PartialEq`. A const counts
//     when the module of the item can name it.
//   - `print={:#x}`, or any other Rust format spec of one value, is the value
//     with that spec.
//
// The `print` setting applies to a Rust marker with no `print=` when it is
// `raw`, `display` or `debug`, as that `print=` does. The settings `go` and
// `config` are for Go markers, and leave the default of a Rust marker above.
// These are errors of the Rust form:
//
//   - `crate=` with `pkg=`.
//   - An empty `print=`, or a value that is not `display`, `debug`, `raw`,
//     `name` or a format spec.
//   - `name=` that names no item, or an item that is not a `const` or `static`,
//     or a `static mut`.
//   - A value with no code that compiles, such as a type with no `Display` and
//     no `Debug` impl, or a spec that the type cannot use, such as `{:x}` for a
//     string. The error holds the message of rustc.
//   - An item in a module with a `#[cfg]` that is false in the test build.
//   - `print=name` when no other const, or two other consts, have the value.
//
// For a C file, `file=` takes the place of `pkg=`, and `name=` is an
// object-like `#define`:
//
//	docgen:const file=<path> name=<DEFINE> [print=value] [code=false] [repo=<name>]
//
// `file=` is a `.c` or `.h` file, relative to the repository root and inside it,
// as for `docgen:code`. The value is the replacement list of the `#define` as the
// source writes it, and docgen never evaluates it: `#define X (1 << 3)` is `(1 << 3)`.
// Whitespace around the text is gone, each backslash and line ending of a
// continuation is one space, and comments are gone, so
// `#define PORT 4001 /* default */` is `4001`. The text of a string or character
// literal stays as it is. The `#define` is found as `docgen:code symbol=` finds it. The
// value is a code span, or with `code=false` the text with no backticks. It needs
// no cargo and no Go toolchain, so it works with none.
//
// `print=value` is the one `print=` value of the C form. It applies to a `#define`
// whose replacement text is exactly one integer literal, and prints the literal
// without its suffix. The literal is decimal, octal (a leading `0`), hexadecimal
// (`0x` or `0X`) or binary (`0b` or `0B`), with `'` between digits as C23 has it.
// The suffix is `u`, `l`, `ll`, `z` or `wb`, or `u` with one of the others in
// either order, in any case, but `ll` in one case. The base and the digits stay as
// written: `#define X 0x10UL` is `0x10`. A literal in parentheses, such as `(10u)`,
// is not one integer literal. Without `print=`, the text is as written, suffix
// included. These are errors of the C form:
//
//   - `file=` that is not a `.c` or `.h` file, or with `pkg=` or `crate=`.
//   - `print=` with a value other than `value`, which is the one that applies.
//   - `print=value` for text that is not one integer literal, such as `(1 << 3)`,
//     `(10u)`, `-1`, `1.5` or a string. The error names the text. A suffix that C
//     does not have, such as `uu`, and an octal literal with a digit 8 or 9, are
//     errors too.
//   - A `name=` that is not an identifier, or that no `#define` has. The error
//     lists the names of the `#define`s of the file.
//   - A name with more than one `#define`, such as one in each branch of an
//     `#ifdef`. The error lists the lines.
//   - A function-like macro, such as `#define F(x) ...`, and a `#define` with
//     no replacement text, such as `#define FLAG`.
//
// With `repo=`, `pkg=`, `crate=` and the C `file=` read the repository of that
// entry of the `repos` setting, at its ref (see Remote repositories).
//
// # docgen:errors
//
// A table of the errors named in the doc comments of the constructors and
// methods of a type. Names resolve in the package, the module packages that it
// imports and the root package of the module. Consts and vars of any error type
// count.
//
//	docgen:errors pkg=<path> type=<Type> [repo=<name>]
//
// For a Rust crate, `type=` is an enum or a struct that derives `Error` of
// [thiserror]:
//
//	docgen:errors crate=<package> type=<path> [repo=<name>]
//
// The table has a row for each variant of the enum, or one row for the struct.
// The columns are the error, Returned by, its `#[error(...)]` message as the
// source writes it, its source and the first sentence of its doc. The message of
// `#[error(transparent)]` is the message of its one field. The source is a field
// with `#[from]` (marked "with From"), `#[source]`, or the name `source`. Unlike
// the Go table, the rows come from the type and not from doc comments. The
// error links to docs.rs when the crate does (see Rust links).
//
// Returned by lists the functions and the methods of the crate that name the
// error in the `# Errors` section of their doc comment, sorted by path and
// written as rustdoc reaches them, such as `store::Store::get` or `repair`. A
// row that no function names has an empty cell. The return type alone names
// nothing, and a function that is not listed for an error is not claimed to
// avoid it. A function counts when it is `pub` and reachable from outside the
// crate, through public modules or a `pub use`, and has no `#[cfg]` of its
// own or of a module above it. It is a free function or a method or an
// associated function of an inherent impl whose type has a one-segment path.
// Methods of trait impls and trait items are not read. The `# Errors` section is
// the text below the heading with the text `Errors` at any level, up to the
// next heading of the same or a higher level, as for `section=`. It names an
// error in a code span, a link, or a reference definition, and not in a code
// block. A name counts when it is:
//
//   - `Enum::Variant`, with any path before `Enum` that leads to the enum when
//     read in the module of the function, as in `crate::errors::Error::NotFound`.
//     A path to another type of the same name is not a match.
//   - `Self::Variant`, in a method of an impl of the enum.
//   - `Variant` alone, when the return type of the function has a path that
//     leads to the enum, such as `Result<T, Error>`. A return type of an alias
//     such as `Result<T>` has no such path, so the section must write
//     `Error::Variant`.
//   - For a struct, a path that leads to the struct.
//
// Naming the enum with no variant lists the function for no row. Only the
// crate of `crate=` is searched. These are errors of the Rust form:
//
//   - `type=` that names no item, or an item that is not an enum or a struct.
//   - A type with no `#[derive(Error)]` or `#[derive(thiserror::Error)]`.
//   - An enum with no variants.
//
// With `repo=`, `pkg=` and `crate=` name a package of the module or the Cargo
// workspace of that entry of the `repos` setting (see Remote repositories).
//
// # docgen:states
//
// The states and the transitions of a state machine, and an SVG diagram of them.
//
//	docgen:states pkg=<path> type=<Type> [run=<regexp>] [diagram=<path>] [repo=<name>]
//
// The diagram goes in `states/<pkg>-<type>.svg` next to the page. `diagram=` gives
// another path, relative to the page, which must end in `.svg` and must not be a
// scanned page. Two machines with one diagram file are an error. `type=` can be an
// alias of a type of the package.
//
// Value receiver methods, promoted methods and methods with no receiver name are
// not recorded, and the output lists them under Not recorded.
//
// For a Rust crate:
//
//	docgen:states crate=<package> type=<path> [run=<filter>] [diagram=<path>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// `type=` is a path from the crate root (see Rust crates) to an enum or a struct
// with no generics. The state of the machine is the variant of an enum:
//
//   - For an enum, the state is its own variant.
//   - For a struct with a method `fn state(&self)` in an inherent impl, the state
//     is the variant of the enum that it returns, or that the reference that it
//     returns points to. A `state` method with parameters or generics, or whose
//     return type is not an enum of the crate with no generics, is an error.
//   - For a struct with no `state` method, the state is the variant of its one
//     field whose type is an enum of the crate. A struct with no such field is an
//     error, and so is a struct with more than one, which lists them.
//
// The rows of the state table are the variants of that enum in source order, with
// their doc comments and no links. A variant with fields is one state, whatever
// its fields hold, and its row shows it as a pattern, such as `Door::Locked { .. }`
// or `Door::Locked(..)`. In the transition table and the diagram, a state is the
// name of its variant.
//
// docgen records the pub methods (`pub` or `pub(...)`) of the inherent impls of the
// type:
//
//   - A method with `&mut self` is a call on the machine. The hook reads the state
//     when the call starts and when it returns, and a change is a transition.
//   - A method with `self` or `mut self` that returns `Self` or the type, an
//     `Option` of it, or a `Result` with it as the `Ok` type, is a transition from
//     the state of `self` to the state of the result. A `None` or `Err` result is
//     no transition. A method with `self` and another return type is not recorded.
//   - An associated function with no `self` that returns the type in one of those
//     forms, such as `new`, is a constructor, and the state of the value that it
//     returns is a first state.
//   - A parameter whose type is an enum of the crate with no generics, or a
//     reference to one, adds its variant to the name of the call, so
//     `door.on(Event::Push)` is `on(Push)` in the tables and the diagram.
//   - A call from one recorded `&mut self` method to another of the same machine is
//     part of the outer call. A recorded call with `self` inside another one on the
//     same thread is part of the outer call.
//
// The output lists the pub methods that could change the state and have no hook
// under Not recorded, with the reason: an `async fn` (async), a `const fn`
// (const), a receiver with a type such as `self: Box<Self>` (self: Type), a
// method with `&mut self` whose return type holds a `&` or a lifetime (returns a
// borrow) or `impl` (returns impl Trait), and a method whose code does not
// compile with the hook (does not build with the hook), such as one that returns
// a type that borrows `self` with an elided lifetime. Methods with `&self`, the
// `state` method, methods that are not pub and items that a macro makes are not
// recorded and not listed. A machine that no constructor makes, such as an enum
// literal or the value of a derived `Default`, has no first state.
//
// The hook goes into a copy of the workspace, as the value test does (see Rust
// crates), so the crate needs no
// dependency on docgen and your files do not change. The body of each recorded
// method runs in a closure with the return type of the method, so `return` and `?`
// work as before, and the hook reads the state before and after the closure. The
// hook is in every build of the copy, not only with `cfg(test)`. It allows the
// lints that its code can trigger, such as `unused` and `unused_qualifications`,
// so a `#![deny(warnings)]` stays, but a lint that the crate sets with
// `#![forbid]` makes each recorded method not build with the hook. docgen runs
// `cargo test --locked -p <crate>` once for each crate and set of features, with
// the machines of all its markers, so the unit tests, the integration tests and
// the doctests of the crate all count. `run=` is a test filter of cargo test,
// which runs each test whose name holds the text, such as `run=lamp` for
// `tests::lamp`. It applies only when each `docgen:states` marker of the crate
// with the same features has one, and then each filter runs. A `run=` that starts
// with `-` is an error.
//
// The diagram goes in `states/<crate>-<path>.svg` next to the page, in lower case,
// with each run of characters other than letters and digits as `-`, such as
// `states/states-lamp-lamp.svg` for `crate=states-lamp type=Lamp`. The rules of
// `diagram=` are those of Go.
//
// These are errors of the Rust form:
//
//   - `type=` that names no item, an item that is not an enum or a struct, or a
//     type with generics.
//   - A struct whose state is not known, as above, and an enum of the state with no
//     variants.
//   - A type with no pub method to record and none under Not recorded.
//   - Tests that do not build with the hook, other than in a recorded method,
//     with the errors of rustc.
//   - A crate that forbids a lint that the hook allows, such as
//     `#![forbid(missing_docs)]`, with the attribute and the lint. A forbid
//     admits no allow, so no method with the hook builds; `#![deny(...)]`
//     keeps the lint an error and admits it.
//   - A test that fails, with the failures that the test binary prints.
//   - Tests that record no transition of a machine with no method under Not
//     recorded.
//
// The Rust form differs from the Go form in these ways. The state is always the
// variant of an enum: Go reads a State method with an integer type, a state type
// that one method returns, or the result of methods that return a bool. A first
// state is a state that a constructor returns, where Go marks the state of a
// machine at the first call that the hook records on it. Rust has no `type=` for a state type, and
// the names of calls hold the variants of enum parameters.
//
// With `repo=`, `pkg=` and `crate=` name a package of the module or the Cargo
// workspace of that entry of the `repos` setting (see Remote repositories). The
// tests run on a copy, and the diagram goes next to the page of the marker, in
// this repository, as with no `repo=`.
//
// # docgen:doc
//
// A doc comment as Markdown: the package doc, or the doc of a type, func, method
// (`Type.Method`), struct field (`Type.Field`), const or var, or one `# heading`
// section of it.
//
//	docgen:doc pkg=<path> [name=<Name>] [section=<heading>] [repo=<name>]
//
// A `pkg=` that names a directory outside the module, such as a tool with a `go.mod`
// of its own, is the package doc of that directory. Its path is relative to the
// repository root. A name with no doc comment and a `section=` with no text are
// errors. Text in backticks in a doc comment is a code span.
//
// The doc of a field is the comment above it, or else the comment at the end of
// its line, as for `docgen:config`. A field of a line with two names, such as
// `Low, High int`, has the comment of that line. `name=Type.Field` is a field of
// the struct that the declaration of `Type` writes, exported or not, and an
// embedded field by the name of its type, such as `Type.Base`. A promoted field,
// one of an embedded struct, is not a name of `Type`: the error names the type
// that declares it, such as `give name=Base.Volts`, and that name works. A name
// that is a field and also a method of the type, such as a field next to the
// method of an embedded type, is an error that names both. A type with no such
// field or method is an error that lists its fields and its methods.
//
// For a Rust crate:
//
//	docgen:doc crate=<package> [name=<path>] [section=<heading>] [repo=<name>]
//
// With no `name=`, it is the crate doc: the `//!` comments of the crate root.
// `name=` is an item or a module (see Rust crates), or a member of a type:
//
//   - `Type::field` is a field of a struct, such as `server::Server::port`. A
//     field of a tuple struct has its index as its name, such as `Port::0`.
//   - `Type::Variant` is a variant of an enum, such as `errors::Error::Read`.
//   - `Type::Variant::field` is a field of a variant, such as
//     `errors::Error::Read::path`, or `Error::Limit::0` for a tuple variant.
//
// `Type` follows `use` declarations, as an item does. A name that is both an
// associated item and a member, such as a method `Config::new` and a field
// `new`, is the one of the two that is `pub`, the one that rustdoc documents: a
// `pub fn file` beside a private field `file` is the method. When both or
// neither are `pub`, the name is an error that names both. A struct with no such field, an enum with
// no such variant and a variant with no such field are errors that list the
// fields or the variants. The doc of a module is the
// `///` above its `mod` line and then the `//!` at the top of its file.
// `#[doc = "..."]` and `#[doc = include_str!("file")]` count. On the page:
//
//   - A heading moves down two levels, so `#` is `###` and `##` is `####`.
//   - A code block with no language, or with only rustdoc words such as
//     `no_run`, is a `rust` block, with no hidden `# ` lines.
//   - An intra-doc link, such as `[Config]` or `[text](crate::Config)`, is a link
//     to docs.rs when the crate has docs there and the path leads to a public
//     item (see Rust links), and is its text otherwise. A reference definition
//     of one is removed. A reference definition outside the section counts.
//
// `section=` is the text below the heading with that text, with no backticks, up
// to the next heading of the same or a higher level. A name with no doc, no such
// heading and a heading with no text are errors, as for Go.
//
// Go links the names of a doc comment to pkg.go.dev with no setting to turn that
// off, and Rust links to docs.rs the same way.
//
// With `repo=`, `pkg=` and `crate=` name a package of the module or the Cargo
// workspace of that entry of the `repos` setting (see Remote repositories).
//
// # docgen:gomod
//
// A line of the `go.mod` of the module, or of the `go.mod` at `file=`. It goes inline
// in a sentence.
//
//	docgen:gomod field=<go|toolchain|module> [file=<repo path>] [code=false] [repo=<name>]
//
// With `code=false`, the value has no backticks, as for `docgen:const`.
//
// With `repo=`, the `go.mod` is the one of the module of that entry of the
// `repos` setting, and `file=` is a path of that repository (see Remote
// repositories).
//
// # docgen:cargo
//
// A value of a Cargo manifest of a Rust workspace, or the table of the features of a
// crate. A value goes inline in a sentence.
//
//	docgen:cargo field=<key> [crate=<package>] [file=<repo path>] [code=false] [repo=<name>]
//	docgen:cargo field=features crate=<package> [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// `field=` is a dotted key path in the TOML file, such as `package.rust-version`,
// `workspace.package.version` or `dependencies.clap.version`. The file is the
// `Cargo.toml` in the module directory, the `Cargo.toml` of the Cargo package
// that `crate=` names (see Rust crates), or the TOML file at `file=`, such as
// `rust-toolchain.toml` with `field=toolchain.channel`. `crate=` and `file=`
// together are an error. Only `crate=` runs cargo.
//
// Workspace inheritance applies, with the `Cargo.toml` of the workspace as the source:
//
//   - A `package` key set to `workspace = true`, such as `version.workspace = true`,
//     has the value of the same key in `[workspace.package]`.
//   - A dependency set to `workspace = true` has the keys of the dependency in
//     `[workspace.dependencies]`, so `dependencies.clap.version` works. `features` of
//     both are one list.
//
// The value is a string, number or boolean as it is, and an array of them is its
// items joined by a comma and a space. These are errors: a table, an array of
// tables or a date as the value, a file that is missing or is not valid TOML, a
// key that is not in the file (the error lists the keys that are there), a key
// below a value that is not a table, and an inherited value that
// `[workspace.package]` or `[workspace.dependencies]` does not have. With
// `code=false`, the value has no backticks, as for `docgen:const`.
//
// With `field=features`, the marker is a table of the features of the package, in name
// order, with the column Default for the ones that the `default` feature enables
// and the column Enables for the items of each, such as other features and `dep:`
// items. A package with no features is an error. `field=features` needs `crate=`,
// and has no `file=` and no `code=`. When the `features` settings or the
// `features=`, `allfeatures=` or `nodefaultfeatures=` of the marker set anything,
// the table has the column Enabled between Default and Enables, with `yes` for
// each feature that the cargo commands of the marker enable: the listed ones,
// the default feature unless `nodefaultfeatures=true`, every feature with
// `allfeatures=true`, and the features of the same package that each of those
// enables. See Rust crates for the arguments.
//
// With `repo=`, the manifests are the ones of the Cargo workspace of that entry
// of the `repos` setting, and `file=` is a path of that repository (see Remote
// repositories).
//
// # docgen:crates
//
// A table of the crates of a Cargo workspace.
//
//	docgen:crates [kind=<lib|proc-macro|bin>] [deps=<normal|dev|build|all>] [match=<glob>] [repo=<name>]
//	              [hide=<column>[,<column>...]] [columns=<metadata.key>[,<metadata.key>...]]
//
// Each row is a crate: its name, its path relative to the repository root, its
// kind (`lib`, `proc-macro` or `bin`, and `lib, bin` for a crate that has both),
// its version, the crates of the same workspace that it depends on, as
// `cargo metadata` reports them, and its description. Rows are in name order.
// The workspace is the one of the Rust markers (see Rust crates).
//
// The description is the `description` of the `Cargo.toml` of the crate, with
// `description.workspace = true` taking `workspace.package.description`. A crate
// with none has the first line of the inner doc comment (`//!`) at the top of its
// crate root, which is the library, or else the first binary: the first
// non-empty `//!` line, with the `#` of a Markdown heading removed and no
// cut at a sentence end. Blank lines, line comments and `#![...]` attributes may
// come before that comment. A block doc comment (`/*! */`), a first doc line
// that is a code fence, an unreadable crate root and a crate with no
// comment give an empty cell. Reading them needs no cargo and no Rust helper, so
// the column is the same with no cargo.
//
//   - `kind=` lists only the crates with a target of that kind.
//   - `deps=` is the kind of dependency in the Depends on column: `normal`, the default,
//     `dev`, `build`, or `all`. With `all`, a dev or build dependency has its kind
//     in parentheses.
//   - `match=` is a glob, as in Go's `path.Match`, for the names of the crates.
//   - `hide=` removes built-in columns from the table. The names are `path`,
//     `kind`, `version`, `depends` (or `depends-on`, the same column) and
//     `description`, in any case, separated by commas. The columns that remain
//     keep their order, and the table with no `hide=` is unchanged. `crate` is
//     the key column, so `hide=crate` is an error; so is a name that is not in
//     the list, which includes the spelling `depends on` and the name of a
//     `columns=` column, and so is a name given twice, `depends` and `depends-on`
//     being the same name. The error lists the names that are valid. A `columns=`
//     column is not hidden by `hide=`: leave its key out of `columns=`. It works with
//     no cargo too.
//   - `columns=` adds a column after Description for each key of the table
//     `[package.metadata]` of the `Cargo.toml` of a crate, in the order given. Each
//     key is a dotted path written as `metadata.<key>[.<key>...]`, so
//     `metadata.docs.tier` is `package.metadata.docs.tier`. The full
//     `package.metadata.` form is not accepted. A key is bare TOML: letters, digits,
//     `-` and `_`, so a quoted key and a key with a dot in it are not possible. The
//     header of the column is the last key, `tier` for that one. A crate with no such
//     key has an empty cell. A string, boolean, number or date has its text, a number
//     as TOML writes it, and an array of those has its items joined by `, `. A table,
//     or an array with a table or an array in it, is an error that names the crate
//     and the key, and so is a bad key. Workspace inheritance does not apply to
//     metadata: `[workspace.metadata]` is not read, and `owner.workspace = true` is a
//     table, so an error. It works with no cargo too, since docgen reads the
//     key from the `Cargo.toml` of the crate, as `cargo metadata` does.
//
// A value that is not one of the lists, a `hide=` name that is not valid, a glob that
// is not valid, a crate outside the repository, no crate that matches and a missing `Cargo.toml` in the module
// directory are errors.
//
// With `repo=`, the table lists the crates of the Cargo workspace of that entry
// of the `repos` setting (see Remote repositories).
//
// # docgen:usage
//
// The usage of a command.
//
//	docgen:usage cmd=<dir> [args="<args>"] [empty=<bool>] [repo=<name>]
//	docgen:usage crate=<package> [bin=<name>] [args="<args>"] [empty=<bool>] [features=<list>] [allfeatures=<bool>] [nodefaultfeatures=<bool>] [repo=<name>]
//
// docgen builds the command in that directory, relative to the repository root,
// and runs it with `-h`. With `args=`, the arguments are that value, split on spaces, such as
// `args="help config"` or `args=--help`. In the value, `\"` starts and ends an
// argument with spaces: `args="--name \"a b\""`.
//
// With `crate=`, the command is a binary of a Cargo package (see Rust crates),
// not a Go command, and `cmd=` is an error with it. `bin=` is the name of the
// binary. It can be left out when the package has one binary, and a name that
// the package does not have is an error that lists the ones it has. docgen
// builds the binary with `cargo build --locked --bin`. The rules for the output
// are the ones below, so a binary that uses clap prints its usage with `-h`, and
// a subcommand with `args="help <name>"` or `args="<name> --help"`. `bin=` with
// no `crate=` is an error.
//
// A build failure, a panic, an exit status other than 0, 1 or 2, or output with
// no line that starts with usage, in any letter case, and no flag line, is an
// error. This also applies to arguments that are not a help flag, so a command
// such as `version` must print a usage line or a flag line, such as
// `usage: tool version`.
//
// Output with nothing in it is an error stating that the command printed nothing
// on stdout or stderr. `empty=true` allows it, and the block is then empty.
// `exit=` is an error on `docgen:usage`, which has its own rules for the exit
// status.
//
// With `repo=`, `cmd=` is a directory of the repository of that entry of the
// `repos` setting and `crate=` a package of its Cargo workspace (see Remote
// repositories).
//
// # docgen:var
//
// The value of a variable of the `vars` setting, as a code span. It goes inline in
// a sentence.
//
//	docgen:var name=<key> [print=<go|raw|config|verb>] [code=false]
//
// A key that is not in `vars` is an error. The value is a string:
//
//   - `print=go`, the default, `print=raw` and `print=config` are the value as
//     it is.
//   - `print=%q`, or any other fmt verb, is the string with that verb:
//     `"v1.2.3"`. A verb that a string cannot use, such as `%d`, is an error.
//   - `print=name` is an error, since a value of `vars` is not a constant.
//   - With `code=false`, the value has no backticks, as for `docgen:const`.
//
// `repo=` is an error: a variable comes from the `vars` of this repository.
//
// # docgen:text
//
// Text from a template, in which `vars` values replace the keys. With no `code=`,
// the text goes inline in a sentence. With `code=`, it is a code block in that
// language, and `code="text"` is a block with no highlighting, so a value can go in a code block, where markers are text.
//
//	docgen:text text="<template>" [code=<language>]
//
// Here `code=` is a language. In `docgen:const`, `docgen:var`, `docgen:gomod` and `docgen:cargo`,
// `code=false` is the one value, for a value with no backticks.
//
// The template has these forms:
//
//   - `{key}` is the value of the variable. A key that is not in `vars` is an error.
//   - `{{` is a literal `{`.
//   - `\n` is a line ending, since an argument is one line.
//   - `\\` is a backslash, so `\\n` is a backslash and an `n`.
//
// `repo=` is an error: a variable comes from the `vars` of this repository.
//
// # docgen:docgen
//
// A page of a sample directory, before and after an update.
//
//	docgen:docgen root=<dir> page=<path in root> [module=<dir>] [repo=<name>]
//
// docgen copies `root` to a temporary directory, runs update on the copy, and
// writes the page before and after it under the headings Before and After. `page`
// and `module` are relative to `root`. The update reads the `.docgen.yaml` of `root`
// for `docs`, `print` and `vars`, and uses the `jobs`, `tags` and `depth` of the
// outer run. The `features` settings of the outer run do not apply to a nested
// run, since the crates of its workspace are not those of the outer run, but the
// markers of its pages can set `features=`. The update always fills `page`, also outside `docs`. `GOWORK` applies only when its file is in `root`. Markers with one
// `root` and `module` use one copy and one update. An error of the update is an
// error of the marker, and a region that the update excerpts counts as used.
// Pages under `root` are not part of the outer run or its checks, unless `root`
// holds the page of the marker.
//
// With `repo=`, `root=` is a directory of the repository of that entry of the
// `repos` setting, at its ref (see Remote repositories). docgen copies it from the
// checkout, and the update reads the `.docgen.yaml` of that `root`.
//
// # docgen:include
//
// A Markdown page, or one section of it, of this repository or of another.
//
//	docgen:include file=<repo path> [section=<heading>] [level=<1-6>] [repo=<name>]
//
// The arguments:
//
//   - `file=` is a Markdown page, relative to the repository root. A file that
//     does not end in `.md` is an error, and so is the page of the marker.
//   - `section=` is the text of a heading of the page, as it renders or as it is
//     written, such as `section="Install"`. The body is that heading and the text
//     up to the next heading of the same or a higher level. A `section=` that
//     starts with `#` is the anchor of the heading instead, such as
//     `section=#install-1`, for a page with two headings of one text. With no
//     `section=`, the body is the whole page.
//   - `level=` is the level of the top heading of the body, from 1 to 6. With no
//     `level=`, it is one more than the level of the last heading before the
//     marker, or 1 when there is none. Each heading of the body moves by the same
//     number of levels, and a heading underlined with `=` or `-` that moves
//     becomes a heading with `#` marks.
//   - `repo=` reads the page from the repository of that entry of the `repos`
//     setting, at its ref (see Remote repositories).
//
// The body is the page as its last update wrote it: a page of this run has its
// markers filled first. The tags of its markers and its region marks go, and
// their bodies stay as text, so the body holds no marker that a run fills again.
// A marker of the included text that the source page has not filled shows no
// value; run update in that repository first.
//
// The links and images of the body work from the page of the marker:
//
//   - A link to a heading of the body, such as `#configure`, goes to that heading
//     in the page of the marker, with the anchor that the heading has there. When
//     the page has a heading of the same text before it, the anchor has a number,
//     such as `#configure-1`.
//   - A relative link of a page of this repository is relative to the directory
//     of the page of the marker, such as `../guide/img/a.png`. A path that starts
//     with `/` stays as it is.
//   - A relative link of a page of another repository, and a link to an anchor
//     of the source page outside the body, is a URL of the file at the commit of
//     the ref: `<web>/blob/<sha>/<path>`, and `<web>/raw/<sha>/<path>` for an
//     image, so that it renders. `<web>` is the `web` of the entry, or the page
//     of a GitHub URL. Such a link of an entry with no `web` is an error.
//   - A relative link or image of a page of another repository to a path under
//     a key of the `mount` of the entry goes to the page that this repository
//     has for it instead: the key, the longest that holds the path, becomes its
//     value, and the link is relative to the directory of the page of the
//     marker, as for a page of this repository, with its anchor. With
//     `mount: {docs/reference/: site/reference/rust/}`, a link
//     `../reference/attributes.md#rename` of `docs/guides/setup.md` that a
//     page `site/guides/setup.md` includes is
//     `../reference/rust/attributes.md#rename`. A path under no key is a URL
//     at the commit, as above, so an entry whose links all map needs no `web`.
//   - A link with a scheme, an autolink and a link in an HTML tag stay as they
//     are.
//
// check reads the links of the body as links of the page of the marker, with its
// line numbers. A URL at the commit of an entry must reach a file of that
// checkout, and its anchor, as a local link must. A link that `mount` maps is a
// local link: the file of this repository must exist, and so must its anchor.
//
// These are errors, with the page and line of the marker:
//
//   - A `section=` that no heading has. The error lists the headings of the page.
//   - A `section=` of more than one heading. The error gives the line and the
//     anchor of each, for a `section=#anchor`.
//   - A heading that would be below level 6, and a `level=` that is not a number
//     from 1 to 6.
//   - A page with no text.
//
// # Remote repositories
//
// A marker with `repo=<name>` reads another repository, at one commit, in place
// of this one. The `repos` setting of the config file names each one, and no flag
// or variable sets it:
//
//	repos:
//	  upstream:
//	    url: https://github.com/example/upstream
//	    ref: v1.2.3
//	  upstream-tip:
//	    url: https://github.com/example/upstream
//	    branch: main
//	  engine:
//	    url: git@github.com:example/engine.git
//	    ref: 2f8b63d199d2db423cf5642ad461f3ee76cc6f8c
//	    module: crates
//
// A name has letters, digits, `_` and `-`. The keys of an entry:
//
//   - `url` is a git URL, such as `https://`, `ssh://`, `git@host:path` or
//     `file://`, or a path relative to the repository root, of a repository or
//     of a git bundle file. It is required.
//   - `ref` is a tag, or a full commit SHA in lower case: 40 hex digits, or 64
//     for a repository with SHA-256 names. Both are fixed pins. A value of 7 to 39
//     hex digits is an error, since a short SHA is not a pin, and a tag that the
//     repository does not have is an error that names `branch`.
//   - `branch` is a branch, whose tip each run reads. An entry has one of `ref`
//     and `branch`. A tag and a branch can have one name, and the two behave in
//     different ways in CI, so the key states which one it is and docgen never
//     guesses.
//   - `module` is the directory of the Go module and of the Cargo workspace in
//     that repository. With none, it is the `module` of the `.docgen.yaml` at the
//     root of that repository, or else its root. It is a key of the entry and not
//     an argument of the marker, since each marker of one repository uses the
//     same one. For a Go module and a Cargo workspace in two directories, give two
//     entries with the same `url` and `ref` and another `module`; the run fetches
//     the commit once.
//   - `web` is the base URL of the repository on the web, in the layout of
//     GitHub, for the links of `docgen:include`. A GitHub URL gives it with no
//     `web`.
//   - `mount` maps paths of that repository to paths of this one, for the links
//     of `docgen:include` (see docgen:include). Each key and value is relative to
//     the root of its repository: a directory with a `/` at its end, such as
//     `docs/reference/: site/reference/rust/`, or a file, such as
//     `README.md: site/upstream.md`. A directory maps to a directory and a file
//     to a file. The longest key that holds a path wins. These are errors: an
//     empty path, an absolute path, a path with a `\`, the root itself, a path
//     with `..` that leaves the repository, a path that is not clean such as
//     `./docs/` or `docs//a/` (the error gives the clean form), a directory key
//     with a file value or the other way round, and two keys of one path such
//     as `docs` and `docs/`. YAML has no two equal keys in one map, so such a
//     file is an error of the config file.
//
// `repo=` works on `docgen:output`, `docgen:code`, `docgen:config`,
// `docgen:configulator`, `docgen:const`, `docgen:errors`, `docgen:states`,
// `docgen:doc`, `docgen:gomod`, `docgen:cargo`, `docgen:crates`,
// `docgen:usage`, `docgen:docgen` and `docgen:include`. On `docgen:var` and
// `docgen:text` it is an error, since a variable comes from the `vars` of this
// repository. A name that is not in `repos` is an error that lists the names.
//
// With `repo=`, `file=`, `cmd=` and `root=` are relative to the root of that
// repository, `exec=` runs in that root, and `pkg=` and
// `crate=` name a package of its module or its Cargo workspace, with the rules of
// this repository. A path that leaves the checkout is an error. A marker needs
// its toolchain, as it does here: go for a Go marker that loads or runs code, and
// cargo for a Rust marker that builds.
//
// docgen runs `git` from the `PATH`, so these markers need git. It fetches the one
// commit with no history, with `git fetch --depth 1 --filter=blob:none`, checks
// it out with no `.git`, and keeps the files in `docgen/repos/<hash of the
// url>/<sha>` of the user cache directory, which later runs reuse. Each entry
// fetches once in a run, nested `docgen:docgen` runs included, and entries with
// one `url` and `ref` share the fetch. A fetch goes to a new directory that it
// renames at the end, so a run at the same time never finds a part of a
// checkout. Nothing writes to a checkout: cargo builds go to a target directory
// of the checkout in the user cache, as they do here (see Rust crates), and the
// value test and the states hook use a copy. A `url` that is a path needs no
// network, so docgen fetches it into the temporary directory of the run on each
// run, the cache does not hold it, and its cargo builds go to the temporary
// directory of the run.
//
// A tag or a SHA in the cache reads no network. A tag is a fixed pin, so a tag
// that moves on the server keeps the commit of its first fetch. A branch reads its
// tip with `git ls-remote` on each run, so the result of check can change after a
// push to that branch, with no change in this repository. Pin a tag or a SHA in a
// repository whose CI runs check, and let Renovate move the pin.
//
// The `offline` setting, `DOCGEN_OFFLINE=1` or `-offline` reads the cache alone,
// as `GOPROXY=off` does for Go modules. It also skips the download of the Go
// modules and the Cargo crates that a page with `exec=` markers starts with. A tag or a SHA that is not in the cache is
// an error with the hint to run once with the network. A branch is the tip of the last
// run with the network, with a notice on standard error that names its SHA, and an
// error when no run has read it.
//
// git runs with your environment, so your git config, credential helpers and SSH
// keys apply, and with `GIT_TERMINAL_PROMPT=0`, so a missing credential is an
// error, not a prompt. docgen adds no token to a URL. A message shows a URL with
// its password as `xxxxx`. Do not put a token in `url`, since the file is
// committed. A failed fetch is an error that names the entry and the URL, with
// the standard error of git.
//
// check reports an entry that no marker of a scanned page reads as `unused:
// .docgen.yaml: repo name`. A link of a page to `<web>/blob/<sha>/<path>`,
// `<web>/tree/<sha>/<path>` or `<web>/raw/<sha>/<path>`, at the commit of an
// entry that the run reads, must reach a file of that checkout, and its anchor,
// or it is broken. check never looks for a newer tag. A Renovate custom manager
// can bump the `ref` of an entry with a GitHub `url` that comes before it:
//
//	{
//	  "customManagers": [
//	    {
//	      "customType": "regex",
//	      "managerFilePatterns": ["/(^|/)\\.docgen\\.yaml$/"],
//	      "matchStrings": [
//	        "url: https://github\\.com/(?<depName>[^/\\s]+/[^/\\s]+?)(?:\\.git)?\\s+ref: (?<currentValue>v\\S+)"
//	      ],
//	      "datasourceTemplate": "github-tags"
//	    }
//	  ]
//	}
//
// The playground runs in a browser, with no git and no access to a git server,
// so a marker with `repo=` is an error there.
//
// # Rust crates
//
// A marker with `crate=` is for Rust: `docgen:const`, `docgen:doc`,
// `docgen:errors`, `docgen:config`, `docgen:configulator`, `docgen:states`,
// `docgen:output`, `docgen:usage` and `docgen:cargo`. `crate=` is the name of a package of the Cargo workspace whose
// `Cargo.toml` is in the module directory, as `cargo metadata` reports it, and
// `docgen:crates` reads the same workspace. A name that is not a package of the
// workspace is an error that lists the packages, and a marker with both
// `crate=` and `pkg=` is an error.
//
// These markers run `cargo` from the `PATH` and need stable Rust. With no
// `cargo` on the `PATH`, docgen reads the workspace from its `Cargo.toml`
// files: the members, with the globs of `workspace.members` and
// `workspace.exclude`, and of each package its fields with workspace
// inheritance, its targets as a manifest lists them or as cargo finds them in
// `src/lib.rs`, `src/main.rs`, `src/bin`, `examples`, `tests` and `benches`,
// its features, and its path dependencies on other members. The markers that
// read only the source then work, given a helper from `DOCGEN_RUST_HELPER`
// (see below): `docgen:doc`, `docgen:errors`, `docgen:const` with
// `print=raw`, `docgen:crates` and `docgen:cargo`, and `docgen:code
// symbol=` in a Rust file. A marker that needs a build, the value test or a
// doctest is an error that names cargo as missing: `docgen:const` with another
// `print=`, `docgen:config`, `docgen:configulator`, `docgen:output` and
// `docgen:usage` with `crate=`. Each cargo command passes `--locked`, so the
// run never changes `Cargo.lock`, and a `Cargo.lock` that is out of date is an
// error with the cargo command that updates it. Cargo downloads crates at the
// versions of `Cargo.lock`. The markers of one run read the workspace once and
// build each binary and example once. Each cargo command, and each program that
// a cargo build made, counts toward the limit on commands at once, as a go
// command does. Each one stops after the `timeout` setting, 10 minutes by default,
// since a cold build of a crate with many dependencies can take longer than the
// 5 minutes that a Go build gets. A `jobs` value other than 0 is the
// `CARGO_BUILD_JOBS` of each command.
//
// cargo builds each workspace into a target directory of its own in the user
// cache directory, `docgen/cargo-target/<hash>`, where the hash is of the
// absolute path of the workspace, never into your `target` directory, and
// `CARGO_TARGET_DIR` of your environment does not change that. The next run
// on the workspace reuses the directory, and cargo rebuilds only what changed
// since, so a run with no change to the code builds nothing. The copies of the
// value test and the states hook are at the same path in each run, in
// `docgen/cargo-target/copies`, each with a target directory of its own, so a
// later run rebuilds the crates of the workspace there but not their
// dependencies. These directories are as large as the `target` directory of
// each workspace and each copy, often some GB, and docgen never removes them.
// Delete `docgen/cargo-target` of the user cache directory to free the space;
// the next run builds all again. When docgen cannot write there, cargo builds
// into the temporary directory of the run, with one notice on standard error,
// and the next run builds all again. A `docgen:docgen` sample is
// a new copy in each run, so it builds into the temporary directory of the
// run. On Linux, `~/.cache/docgen/cargo-target`, or the one of
// `XDG_CACHE_HOME`; on macOS, `~/Library/Caches/docgen/cargo-target`; on
// Windows, `docgen` and then `cargo-target` in `%LocalAppData%`.
//
// Two runs on one workspace at the same time, such as a pre-commit hook and an
// editor, are safe. Cargo locks the target directory for each build. The cargo
// commands of a run build at the same time, but a doctest run waits for the
// others to end and runs alone: rustdoc reads the libraries of the
// dependencies after cargo unlocks the target directory, and another command
// that rebuilt one of them then would fail the doctests with `extern location
// ... does not exist`. docgen holds a lock on the file `docgen.lock` in the
// target directory for this, shared for each cargo command and exclusive for a
// doctest run, so the rule holds across runs too. Programs that a cargo build
// made still run next to a doctest run. When another run uses a copy of the
// value test or the states hook, the copy goes to the temporary directory of
// the run instead. On Windows the lock holds only in one run: two runs at once
// can fail a doctest marker, and a second run fixes it.
//
// `docgen:const`, `docgen:doc`, `docgen:errors`, `docgen:config` and
// `docgen:configulator` read the library of the package, or else its binary with the name of the package,
// or else its one binary. `name=` and `type=` are paths from the crate root,
// such as `limits::MAX_JOBS`, with or without `crate::`. A path can go through a
// `use` of the crate, such as a `pub use` at the root. An associated item of an
// inherent impl is `Type::NAME`. A path that names nothing is an error that
// lists the names of the nearest module.
//
// docgen reads the module tree with a helper program that uses syn. Your cargo
// builds it once, with `cargo build --release --locked`, into `rust-helper` below
// docgen in the user cache directory, for each version of the helper and of
// rustc. Two runs at the same time each build to a new directory and rename the
// result, so neither reads a part of the other. The helper needs Rust 1.71 or
// later, and an older rustc is an error. A failed build is an error with the
// output of cargo. The tree follows each `mod` line: inline modules, `foo.rs`
// and `foo/mod.rs` files and `#[path]`. A module with a `#[cfg]` is read as any
// other. A file that does not parse, and a module with no file and no `#[cfg]`,
// are errors. What the helper skips is a warning on standard error that names
// the crate and the file, such as a module with a `#[cfg]` and no file, a
// `#[doc = include_str!(...)]` whose file is missing, or a `#[doc]` value that
// is not a string.
//
// The environment variable `DOCGEN_RUST_HELPER` names a helper program that
// was built before the run, relative to the working directory, such as a
// build of `internal/rustsrc/helper` of the same docgen version for another
// system. docgen then runs it and checks no rustc and builds nothing, so
// the markers that read only the source need no Rust toolchain. A path that is
// not a regular file is an error of each marker that needs the helper. The
// playground sets it to its `wasm32-wasip1` build of the helper.
//
// A value comes from the value test of the crate. docgen copies the workspace,
// with no `target` directory, adds a
// `#[cfg(test)]` module with one test to each module with a value, and runs
// `cargo test --locked` once for each crate of the run, so private items work.
// The added module allows all lints, so a `#![deny(warnings)]` stays. The crate
// must build in test mode with its dev-dependencies. When the code of one value
// does not compile, a second run prints the other values.
//
// # Rust links
//
// Go output links names to pkg.go.dev, and Rust output links them to docs.rs, in
// the Error column of the table of `docgen:errors` and in the intra-doc links of
// `docgen:doc`. Nothing is fetched: a URL is built from the manifest and the
// source, and no setting turns links off, as for Go. A crate has links when:
//
//   - Its `Cargo.toml` allows a publish to crates.io: `publish` is not set, or
//     it lists `crates-io`. `publish = false` or a list of other registries has
//     none, and the text of a link stays text, so the docs of a private crate
//     have no dead links. docgen does not check crates.io, so a crate that
//     has never been published has links that do not work yet.
//   - It has a library, since docs.rs builds the library.
//
// The URL is `https://docs.rs/<package>/latest/<library>/<path>`, with the
// package name and the name of the library target, which has `_` for `-`. The
// version is `latest`, as Go links go to the latest version on pkg.go.dev, so a
// version that is not on docs.rs yet does not give a dead link.
// The path is the module path and the page of the item:
//
//   - A module is `<module>/index.html`, and the crate root is `index.html`.
//   - `struct.Name.html`, `enum.Name.html`, `union.Name.html`,
//     `trait.Name.html`, `type.Name.html`, `fn.name.html`,
//     `constant.NAME.html` for a const, `static.NAME.html` and
//     `macro.name.html`. A macro with `#[macro_export]` is at the crate root,
//     wherever it is defined. Generics change nothing: `struct Config<T>` is
//     `struct.Config.html`.
//   - A variant of an enum is the page of the enum with `#variant.Name`. A pub
//     field of a struct is `#structfield.name`, a pub method or associated fn of
//     an inherent impl is `#method.name` and a pub associated const is
//     `#associatedconstant.NAME`, on the page of the type.
//
// A link needs a public item: it is `pub`, it has no `#[cfg]` of its own or of
// a module above it, and each module on its path is `pub`. The page is where
// rustdoc puts the item: the module that defines it when it is public. When it
// is in a private module, the page is at the shortest `pub use` from a public
// module, under the name that the `pub use` gives, with a glob `pub use` too.
// An item that is not public, whose module has a `#[cfg]`, or that no `pub use`
// shows, has no link, and neither has an item that is a trait item.
//
// An intra-doc link resolves in the module of the item that the doc belongs to,
// and for the doc of a module in that module and then in its parent, as `///` on
// the `mod` line is in the parent. The path may start with `crate::`, `self::`
// or `super::`, or with a name in scope that a `use` brought in. A
// disambiguator such as `struct@`, a `()` after a fn and a `!` after a macro are
// removed. A path into another crate, including another package of the
// workspace, or `Self`, is not resolved, and the link is its text.
//
// # Cargo features
//
// The `features`, `all-features` and `no-default-features` settings choose the
// Cargo features of each cargo command that builds a crate for a marker: the
// build of a binary or example for `docgen:output` and `docgen:usage`, `cargo
// test --doc` for a doctest, the value test of `docgen:const`, `docgen:config`
// and `docgen:configulator`, and the test run of `docgen:states`. The setting is for the workspace as a whole, so it
// applies to each crate that has what it names, and cargo gets the flags of the
// crate of the command, with `--package`:
//
//   - A `features` entry that is a feature, such as `serde`, enables it in each
//     crate that has a feature of that name, and in no other. An entry
//     `crate/feature`, such as `core-a/strict`, enables it in `crate` alone.
//     A feature of a dependency, such as `serde/derive`, is not a valid entry; the
//     crate that depends on it has a feature that turns it on.
//   - `all-features` passes `--all-features` and `no-default-features` passes
//     `--no-default-features`, to each command.
//   - An entry that no crate has as a feature, a crate that is not in the
//     workspace, and a feature that the crate does not have, are errors that list
//     the crates or the features. A name has letters, digits, `_`, `-`, `+` and
//     dots. The error of a command that cargo rejects, such as a build of an
//     example with a `required-features` that the setting does not enable, is the
//     message of cargo.
//
// A marker that runs cargo can set its own with `features=`, which is a list in
// the form of the setting and replaces the list of the setting, and
// `allfeatures=` and `nodefaultfeatures=`, which are `true` or `false` and replace
// the setting of the same name. An argument that the marker does not set keeps
// the setting. `docgen:const`, `docgen:config`, `docgen:configulator`, `docgen:usage` with
// `crate=`, `docgen:output` with `crate=`, `docgen:states` with `crate=` and
// `docgen:cargo field=features` take the three. `docgen:doc`, `docgen:errors` and `docgen:crates` run no cargo
// command that builds, so `features=` on them is an error, and a `docgen:const`
// with `print=raw` reads the source and ignores the features, as does a
// `docgen:config` with `print=raw` when the source writes each default. docgen builds each
// binary and example once for each set of features, and runs one value test, one
// doctest run and one states test for each crate and set of features, so markers with the same
// features share their work. A nested `docgen:docgen` run does not use the
// settings of the outer run; its markers can set `features=`.
//
// What a feature does not change: the helper that reads the module tree reads
// each module and item regardless of its `#[cfg]`, so `docgen:doc`,
// `docgen:errors` and `print=raw` show an item behind a feature that is off.
// `cargo metadata` runs with `--no-deps` and lists all features of a crate
// whatever is enabled, so `docgen:crates` and the features table are the same for
// every setting. A value is different: it comes from the value test, which builds
// the crate with the features of the marker, so a const behind
// `#[cfg(feature = "big")]` has a value only when `big` is enabled. With it off,
// the value is an error: for a const in a module that the feature gates, the test
// printed no value for it, and for a const that the feature gates in a module
// that is built, the test code does not compile because rustc cannot find the
// item. Both errors name the `#[cfg]` and end with a hint to enable the feature
// with the `features` setting or `features=`. A doctest of an item that a feature gates is
// not run with the feature off, so it is the error that the crate has no doctest
// for the item.
//
// # Marker rules
//
//   - Arguments that hold spaces take double quotes: `section="Build tags"`.
//   - In double quotes, `\"` is a double quote, and any other backslash stays.
//   - An optional argument with an empty value, such as `region=""`, is an error.
//   - A `file=`, `cmd=`, `pkg=`, `root=` or `diagram=` value that leaves the repository is
//     an error, also through a symlink. Symlinks inside the repository work, and
//     a symlink in the `root` of `docgen:docgen` must stay in that `root`.
//   - A generated file that leaves the repository through a symlink is an error,
//     before any read or write.
//   - A comment in the form of a docgen tag that is not valid, in any letter
//     case, is an error, and so is a close tag with no open tag.
//   - Marker text in a fenced code block or an inline code span is text, and so
//     is `\<!--`. An indented code block outside a marker is not text, so a marker
//     shown that way is a real marker.
//   - Generated text outside code shows the tag comments as `&lt;!--`.
//   - The marks of a region can be in a page, as `docgen:region` and `docgen:end`
//     comments.
//   - CRLF line endings in a page stay.
//   - White space or > before a close tag stays, and the lines of the body get no
//     prefix, so a block marker in a blockquote has its generated body outside
//     the quote.
//
// # Checks of check
//
// check also reads the repository, and update does not. Each result is a line on
// standard error, sorted, and check exits 1. A directory argument limits which
// pages check renders and checks for broken links, but the unused results
// count the markers of every page of the repository scan: check reads the
// markers of the pages outside the directory and runs none of them. When one of
// those pages does not parse, check reports no unused results.
//
//   - `unused: path:line: docgen:region name` is a region that no `region=` of a
//     page of the repository excerpts. The scan starts at the repository root, skips the
//     directories of a page scan, the paths that git ignores other than scanned
//     pages, and the pages under a `docgen:docgen` root, and skips binary files and
//     files over 1 MiB. A path that cannot be read is an error, and the other
//     results still print.
//   - `unused: path: docgen:states diagram` is an SVG file in a `states` directory
//     next to a scanned page that no `docgen:states` marker writes.
//   - `unused: .docgen.yaml: var name` is a variable of the `vars` setting that no
//     marker of a page of the repository reads. The path is the config file of the run.
//   - `unused: .docgen.yaml: repo name` is an entry of the `repos` setting that
//     no marker of a page of the repository reads.
//   - `broken: page:line: target` is a link, image or reference definition of a
//     scanned page that reaches nothing: a missing file, a path that leaves the
//     repository, a missing anchor, or a label with no definition. Anchors follow
//     the rules of GitHub. A path that starts with `/` is relative to the
//     repository root. Links with a scheme are not fetched, other than a URL at
//     the commit of an entry of `repos` that the run reads, which must reach a
//     file of that checkout and its anchor. Code and HTML blocks are text. Line
//     numbers refer to the text that update writes, so a link of the body of a
//     `docgen:include` has the line of the page of the marker.
//
// A region mark with no pair, and a name twice in one file, are errors with path
// and line.
//
// # Defaults
//
// The Default column of `docgen:config` holds the value that your code applies,
// not what a doc comment states. In this code, the default of `Wait` is
// `DefaultWait`:
//
//	func NewLamp(c Config) *Lamp {
//		wait := c.Wait
//		if wait == 0 {
//			wait = DefaultWait
//		}
//		return &Lamp{wait: wait}
//	}
//
// `wait` is a copy of `c.Wait`. The condition of the `if` is `wait == 0`, and its
// body has `wait = DefaultWait`. docgen finds this in the source and does not run
// the code to find it.
//
// # States and transitions
//
// The state table lists the states of a machine. The transition table lists each
// change of state that your tests make. Both come from running the tests, so a
// transition that no test makes is not in the table. The state table marks the
// states that no test reached.
//
// `type=` names one of these:
//
//   - The machine type, when it has a State method that returns an integer type.
//   - The state type, when one method of one type of the package returns it. That
//     method can take one argument, such as `SlotState(Slot)`. docgen then reads
//     the state for each exported constant of the argument type.
//   - A machine with no State method. Its state is the result of its exported
//     methods with no argument that return a `bool` or a `(value, bool)`, and of
//     `Len()`, as 0 or not 0.
//
// The states are the constants of the state type, in value order, with their doc
// comments. A value that the tests reached with no exported constant is listed as
// `value N`, with no link.
//
// To record transitions, docgen runs `go test` with a hook at the top of each
// exported method of the machine type:
//
//   - The hook reads the state when a method call starts and when it returns. When
//     the two differ, it records both states and the method name.
//   - A call from one exported method to another of the same machine is part of the
//     outer call.
//   - The hook allocates nothing, so a test that counts allocations still passes.
//   - A test that fails under the hook fails the run.
//   - The hook exists only in a go build overlay in the user cache directory, for
//     that `go test` run. Your source and your builds do not change.
//
// A new state, a new transition or a method that no longer changes the state fails
// check until you run update.
//
// The diagram is an SVG file with one box per state, in value order. A transition
// to a later state is an arc above the boxes, and a transition to an earlier state
// is an arc below them. Each arc has the method names as its label.
//
// A machine of a Rust crate has its own rules, which docgen:states lists.
//
// # Environment
//
// docgen runs go with your environment, so `GOPROXY`, `GOWORK` and `GOFLAGS` work
// as they do for any go command. The go command downloads missing modules at the
// versions that `go.mod` and `go.sum` pin. Set `GOPROXY=off` to forbid the network. `jobs`
// adds `-p` to `GOFLAGS` and `tags` adds `-tags`, joined with the value of
// `go env -w GOFLAGS`.
//
// cargo runs with your environment too, other than `CARGO_TARGET_DIR` and
// `CARGO_BUILD_TARGET_DIR`: docgen sets the target directory; see Rust crates.
//
// `DOCGEN_OFFLINE=1` makes the repositories of the `repos` setting come from the
// cache alone, and skips the download of the Go modules and Cargo crates of
// `exec=` markers; see Remote repositories. git runs with your environment and
// `GIT_TERMINAL_PROMPT=0`.
//
// `GOTMPDIR` is a new directory for each run, below docgen in the user cache
// directory, so that builds are not on a tmpfs. docgen removes it at the end of
// the run, also after an interrupt, so a go command that the interrupt ends
// leaves no build directory.
//
// [configulator]: https://github.com/USA-RedDragon/configulator
// [configulator-rs]: https://github.com/USA-RedDragon/configulator-rs
// [thiserror]: https://docs.rs/thiserror
package main
