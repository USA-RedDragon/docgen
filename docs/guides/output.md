# Show output

Put the output of an Example, a program or a command in a page.

## An Example

`go test` checks the `// Output:` comment, so a wrong comment fails the run.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/machine/example_test.go symbol=ExampleLamp -->
```go
func ExampleLamp() {
	l, _ := machine.NewLamp(machine.Config{})
	_ = l.Start(0)
	fmt.Println(l.State() == machine.LampOn)
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output.md -->
#### Before

```
# Example

<!-- docgen:output test=machine.ExampleLamp -->
<!-- /docgen:output -->
```

#### After

````
# Example

<!-- docgen:output test=machine.ExampleLamp -->
```text
true
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

## A program or a command

`cmd=` runs the Go program in any directory of the repository. `exec=` runs a shell command in the repository root.

Before the first `exec=` command of a run, docgen downloads the Go modules (`go mod download`) and the Cargo crates (`cargo fetch --locked`) of the repository, once. A command that builds or runs code, with `exit=` showing its standard error, then prints the same on a cold CI cache as on a warm one, with no `go: downloading` lines. The `offline` setting skips the download.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/hello/main.go symbol=main -->
```go
func main() {
	fmt.Println("hello from the fixture")
}
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/go.mod -->
```
module github.com/USA-RedDragon/docgen/v2

go 1.24.0
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output-run.md -->
#### Before

```
<!-- docgen:output cmd=v2/examples/hello -->
<!-- /docgen:output -->

<!-- docgen:output exec="head -n 1 v2/go.mod" -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output cmd=v2/examples/hello -->
```text
hello from the fixture
```
<!-- /docgen:output -->

<!-- docgen:output exec="head -n 1 v2/go.mod" -->
```text
module github.com/USA-RedDragon/docgen/v2
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

Both run on each `update` and `check`, also in CI. The output must be the same on each run. A nonzero exit status is an error, and so is output with nothing in it (see Troubleshooting).

## Choose the language of the block

The block of a program or a command has the info string `text`. `code=<language>` sets another one, so that a page highlights the output as JSON, YAML or a shell session. It works with `cmd=`, `exec=`, `test=`, `example=` and `bin=`, and with `exit=` the combined output gets the language.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/settings/main.go symbol=main -->
```go
func main() {
	fmt.Println(`{"name": "lamp", "timeout": "30s"}`)
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output-code.md -->
#### Before

```
<!-- docgen:output cmd=v2/examples/settings code=json -->
<!-- /docgen:output -->

<!-- docgen:output exec="head -n 1 v2/go.mod" code=gomod -->
<!-- /docgen:output -->

<!-- docgen:output test=machine.ExampleLamp code=json -->
<!-- /docgen:output -->

<!-- docgen:output cmd=v2/examples/fail exit=2 code=console -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output cmd=v2/examples/settings code=json -->
```json
{"name": "lamp", "timeout": "30s"}
```
<!-- /docgen:output -->

<!-- docgen:output exec="head -n 1 v2/go.mod" code=gomod -->
```gomod
module github.com/USA-RedDragon/docgen/v2
```
<!-- /docgen:output -->

<!-- docgen:output test=machine.ExampleLamp code=json -->
```json
true
```
<!-- /docgen:output -->

<!-- docgen:output cmd=v2/examples/fail exit=2 code=console -->
```console
loading lamp.yaml
error: lamp.yaml: no such file
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

## Generate a Markdown table

A program can print Markdown, such as a table of what it found, and the page then shows a real table. `code=false` inserts the output as it is, with no code block. Because the output is text of the page, docgen checks it like text that a person wrote: a broken link or anchor in it is reported by `check`, and a heading in it has an anchor of the page.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/table/main.go symbol=main -->
```go
func main() {
	fmt.Println("| State | Meaning |")
	fmt.Println("|-------|---------|")
	fmt.Println("| off | The lamp is dark. |")
	fmt.Println("| on | The lamp is lit. |")
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output-plain.md -->
#### Before

```
<!-- docgen:output cmd=v2/examples/table code=false -->
<!-- /docgen:output -->

<!-- docgen:output exec="true" empty=true code=false -->
<!-- /docgen:output -->
```

#### After

```
<!-- docgen:output cmd=v2/examples/table code=false -->
| State | Meaning |
|-------|---------|
| off | The lamp is dark. |
| on | The lamp is lit. |
<!-- /docgen:output -->

<!-- docgen:output exec="true" empty=true code=false -->
<!-- /docgen:output -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

The first marker of that page, as it renders:

<!-- docgen:output cmd=internal/cli/testdata/repo/v2/examples/table code=false -->
| State | Meaning |
|-------|---------|
| off | The lamp is dark. |
| on | The lamp is lit. |
<!-- /docgen:output -->

The same works for a Rust example or binary:

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/run-c/examples/table.rs -->
```rust
fn main() {
    println!("| Name | Greeting |");
    println!("|------|----------|");
    for name in ["Ada", "Grace"] {
        println!("| {} | {} |", name, run_c::greeting(name));
    }
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-run-plain.md -->
#### Before

```
<!-- docgen:output crate=run-c example=table code=false -->
<!-- /docgen:output -->
```

#### After

```
<!-- docgen:output crate=run-c example=table code=false -->
| Name | Greeting |
|------|----------|
| Ada | Hello, Ada! |
| Grace | Hello, Grace! |
<!-- /docgen:output -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

Output with `code=false` cannot change the page around it. Output that holds a docgen marker, a region mark or a close tag outside code is an error that names the comment, and so is an HTML comment with no end. `empty=true` allows output with nothing in it, and then nothing stands between the tags. A `doctest=` always shows a Rust block, so `code=` with it is an error.

## A Rust example or binary

`crate=` names a Cargo package of the Cargo workspace in the module directory. `example=` builds an example of the package with `cargo build --locked --example` and runs it, and `bin=` does the same for a binary. `args=` gives the arguments of the program. Builds go to the temporary directory of the run, and the markers of one run, `docgen:usage` included, build each example and binary once.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/run-c/examples/greet.rs -->
```rust
fn main() {
    let mut names: Vec<String> = std::env::args().skip(1).collect();
    if names.is_empty() {
        names.push("world".to_string());
    }
    for name in names {
        println!("{}", run_c::greeting(&name));
    }
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-run.md -->
#### Before

```
<!-- docgen:output crate=run-c example=greet -->
<!-- /docgen:output -->

<!-- docgen:output crate=run-c example=greet args="Ada Lovelace" -->
<!-- /docgen:output -->

<!-- docgen:output crate=run-c bin=run-c -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output crate=run-c example=greet -->
```text
Hello, world!
```
<!-- /docgen:output -->

<!-- docgen:output crate=run-c example=greet args="Ada Lovelace" -->
```text
Hello, Ada!
Hello, Lovelace!
```
<!-- /docgen:output -->

<!-- docgen:output crate=run-c bin=run-c -->
```text
Hello, bin!
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

As for `cmd=`, the output must be the same on each run, and a nonzero exit status is an error that holds the standard error of the program.

## A Rust doctest

A doctest has no expected output, so `doctest=` shows the code of the doctests of an item as Rust code blocks, without the lines that rustdoc hides. It also runs `cargo test --doc` on them, so check and update fail when a doctest does not compile or fails, and the page cannot show a broken example. Doctests of one crate run in one cargo command.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/rust/crates/run-c/src/lib.rs region=area -->
````rust
/// The area of a rectangle.
///
/// ```
/// use run_c::shapes::area;
///
/// assert_eq!(area(3, 4), 12);
/// ```
///
/// A square is a rectangle:
///
/// ```
/// assert_eq!(run_c::shapes::area(5, 5), 25);
/// ```
pub fn area(w: u32, h: u32) -> u32 {
    w * h
}
````
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/rust module=. page=docs/guide-doctest.md -->
#### Before

```
<!-- docgen:output crate=run-c doctest=shapes::area -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output crate=run-c doctest=shapes::area -->
```rust
use run_c::shapes::area;

assert_eq!(area(3, 4), 12);
```

```rust
assert_eq!(run_c::shapes::area(5, 5), 25);
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

The path of the item is the one that rustdoc prints, such as `shapes::area` or `Counter::next`. A doctest with `ignore`, an item with no doctest and a crate with no library are errors.

For all options, see [`docgen:output`](../reference/markers.md#docgenoutput).

## Troubleshooting

An output block that would be empty is an error, so a page never ships an empty code block. The error states that the command printed nothing on stdout and shows what it wrote to standard error. A command like `cd tools && tool run; true` that fails and prints only an error message gives this error, because `; true` hides the failure and the message is on standard error.

- To show a command that fails on purpose, add `exit=<n>`, the exit status that it must end with. Any other status is an error that names the expected and the actual status. The block then holds the standard output and the standard error together, in the order the program wrote them, as a terminal shows them. `exit=` works with `cmd=`, `exec=`, `example=` and `bin=`.
- To show output that is meant to be empty, add `empty=true`. It allows empty output and does not require it.

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/fail/main.go symbol=main -->
```go
func main() {
	fmt.Println("loading lamp.yaml")
	fmt.Fprintln(os.Stderr, "error: lamp.yaml: no such file")
	os.Exit(2)
}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output-exit.md -->
#### Before

```
<!-- docgen:output cmd=v2/examples/fail exit=2 -->
<!-- /docgen:output -->

<!-- docgen:output exec="echo checking; echo 'error: lamp.yaml not found' >&2; exit 1" exit=1 -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output cmd=v2/examples/fail exit=2 -->
```text
loading lamp.yaml
error: lamp.yaml: no such file
```
<!-- /docgen:output -->

<!-- docgen:output exec="echo checking; echo 'error: lamp.yaml not found' >&2; exit 1" exit=1 -->
```text
checking
error: lamp.yaml not found
```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/repo/v2/examples/quiet/main.go symbol=main -->
```go
func main() {}
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/repo module=v2 page=docs/machines/guide-output-empty.md -->
#### Before

```
<!-- docgen:output exec="grep unknown v2/go.mod; true" empty=true -->
<!-- /docgen:output -->

<!-- docgen:output cmd=v2/examples/quiet empty=true -->
<!-- /docgen:output -->
```

#### After

````
<!-- docgen:output exec="grep unknown v2/go.mod; true" empty=true -->
```text

```
<!-- /docgen:output -->

<!-- docgen:output cmd=v2/examples/quiet empty=true -->
```text

```
<!-- /docgen:output -->
````
<!-- /docgen:docgen -->
<!-- /site:editor -->
