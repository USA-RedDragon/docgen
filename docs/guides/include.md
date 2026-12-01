# Include a page

Put a whole Markdown page, or one section of it, in another page. The page can be in your repository or in another one.

## Include a whole page

`file=` is a page of your repository, relative to the root. With no `section=`, the body is the whole page.

#### A whole local page

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/remote/docs/shared/notes.md -->
```
# Release notes

The team <!-- docgen:var name=team --><!-- /docgen:var --> writes these notes.

## Checks

Each release passes [the checks](#checks) and the [lamp test](../../upstream/README.md).

![The diagram](img/diagram.svg)
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/include-file.md -->
#### Before

```
# Handbook

## Notes

<!-- docgen:include file=docs/shared/notes.md -->
<!-- /docgen:include -->
```

#### After

```
# Handbook

## Notes

<!-- docgen:include file=docs/shared/notes.md -->
### Release notes

The team `N0CALL` writes these notes.

#### Checks

Each release passes [the checks](#checks) and the [lamp test](../upstream/README.md).

![The diagram](shared/img/diagram.svg)
<!-- /docgen:include -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

The top heading of the body is one level below the last heading before the marker. Here the last heading is the level 2 heading `## Notes`, so the title of the page is a level 3 heading.

## Include a section

`section=` is the text of a heading, as it renders or as it is written. The body is that heading and the text up to the next heading of the same or a higher level. With `repo=`, the page comes from another repository at its ref. See [Quote another repository](remote-repos.md).

#### A section of a page in another repository, with `section=` and `repo=`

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
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/include-section.md -->
#### Before

```
# Fork

## Upstream install

<!-- docgen:include repo=upstream file=README.md section=Install -->
<!-- /docgen:include -->
```

#### After

```
# Fork

## Upstream install

<!-- docgen:include repo=upstream file=README.md section=Install -->
### Install

Run [the install script](https://github.com/example/upstream/blob/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/scripts/install.sh), then read [Configure](#configure) and [Usage](https://github.com/example/upstream/blob/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/README.md#usage).

![The logo](https://github.com/example/upstream/raw/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/docs/logo.svg)

A lamp waits `250ms` before it starts.

#### Configure

The fields are in [the config of the lamp](https://github.com/example/upstream/blob/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/v2/machine/machine.go).
<!-- /docgen:include -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

The headings move by the same number of levels, so the section sits under the heading of the page. A heading underlined with `=` or `-` that moves becomes a heading with `#` marks.

## Set the level

`level=` is the level of the top heading of the body, from 1 to 6. Without it, the level is one more than the last heading before the marker, or 1 when there is none.

#### Two sections with `level=`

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
<!-- docgen:code file=internal/cli/testdata/remote/docs/shared/notes.md -->
```
# Release notes

The team <!-- docgen:var name=team --><!-- /docgen:var --> writes these notes.

## Checks

Each release passes [the checks](#checks) and the [lamp test](../../upstream/README.md).

![The diagram](img/diagram.svg)
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/include-level.md -->
#### Before

```
# Fork

<!-- docgen:include repo=upstream file=README.md section=Configure level=2 -->
<!-- /docgen:include -->

<!-- docgen:include file=docs/shared/notes.md section=Checks level=4 -->
<!-- /docgen:include -->
```

#### After

```
# Fork

<!-- docgen:include repo=upstream file=README.md section=Configure level=2 -->
## Configure

The fields are in [the config of the lamp](https://github.com/example/upstream/blob/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/v2/machine/machine.go).
<!-- /docgen:include -->

<!-- docgen:include file=docs/shared/notes.md section=Checks level=4 -->
#### Checks

Each release passes [the checks](#checks) and the [lamp test](../upstream/README.md).

![The diagram](shared/img/diagram.svg)
<!-- /docgen:include -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

A heading that would be below level 6 is an error.

## Links and images

The links and images of the body work from the page of the marker:

- A relative link of a page of your repository is re-based to the directory of the page of the marker. A path that starts with `/` stays as it is.
- A relative link of a page of another repository becomes a URL of the file at the commit of the ref: `<web>/blob/<sha>/<path>`, and `<web>/raw/<sha>/<path>` for an image, so that it renders. `<web>` is the `web` of the entry, or the page of a GitHub URL. With no `web` on a URL that is not GitHub, such a link is an error.
- A link with a scheme, an autolink and a link in an HTML tag stay as they are.

In the section above, the links of the install section point to the files of the other repository, and the image is a `raw` URL.

## Link to your own copy of a page

A site that publishes the pages of another repository wants their links to go to its own copies, not to the other repository. Give the entry a `mount:` map from a path of the other repository to the path of your repository that holds it: a directory with `/` at its end, or a file. A relative link or image of the included text under a key goes to the page here, relative to the page of the marker, with its anchor:

#### A link of another repository to a page of this one, with `mount:`

<!-- site:editor -->
<!-- docgen:code file=internal/cli/testdata/remote/.docgen.yaml symbol=repos.upstream-mount -->
```yaml
upstream-mount:
  url: upstream.bundle
  ref: v1.0.0
  web: https://github.com/example/upstream
  mount:
    docs/reference/: docs/reference/upstream/
    docs/logo.svg: docs/shared/img/logo.svg
```
<!-- /docgen:code -->
<!-- docgen:code file=internal/cli/testdata/remote/upstream/docs/guides/rust.md -->
```
# Rust

## Attributes

Each field takes [the attributes](../reference/attributes.md#rename). The lamp reads them in [its config](../../v2/machine/machine.go).

![The logo](../logo.svg)
```
<!-- /docgen:code -->
<!-- docgen:docgen root=internal/cli/testdata/remote page=docs/include-mount.md -->
#### Before

```
# Fork

<!-- docgen:include repo=upstream-mount file=docs/guides/rust.md section=Attributes -->
<!-- /docgen:include -->
```

#### After

```
# Fork

<!-- docgen:include repo=upstream-mount file=docs/guides/rust.md section=Attributes -->
## Attributes

Each field takes [the attributes](reference/upstream/attributes.md#rename). The lamp reads them in [its config](https://github.com/example/upstream/blob/7e125a407ab56c8f1a5377dee0ae13217f05a4b7/v2/machine/machine.go).

![The logo](shared/img/logo.svg)
<!-- /docgen:include -->
```
<!-- /docgen:docgen -->
<!-- /site:editor -->

The link to the reference goes to `reference/upstream/attributes.md` and the logo to `shared/img/logo.svg`, both in this repository. The link to the Go file is under no key, so it stays a URL at the commit.

- The longest key that holds a path wins, so `docs/: site/` and `docs/reference/: site/reference/rust/` can go together.
- check reads a mapped link as a link of your repository: the file must exist here, and so must its anchor.
- An entry whose links all map needs no `web`.
- Keys and values are clean paths relative to the root of their repository, with no `..` and no leading `/`. A directory maps to a directory and a file to a file. For the full rules, see [Remote repositories](../reference/markers.md#remote-repositories).

## Anchors

A link to a heading of the body, such as `#configure`, goes to that heading in your page, with the anchor it has there. When your page has a heading with the same text before it, the anchor gets a number, such as `#configure-1`.

A link to an anchor of the source page outside the body is a URL of the source page at the commit.

check reads the links of the body as links of your page, with its line numbers. A URL at the commit of an entry must reach a file of that checkout and its anchor.

## Markers in the included text

The body is the page as its last update wrote it. The tags of its markers and its region marks go, and their bodies stay as text. The body holds no marker that a run fills again. In the example above, the variable of the notes page shows its value.

A marker of the included text that the source page has not filled shows no value. Run `update` in that repository first.

## Pick one of two headings

When a page has two headings with one text, `section=` of that text is an error that gives the line and the anchor of each. Use the anchor instead:

```
<!-- docgen:include repo=upstream file=README.md section=#configure-1 -->
<!-- /docgen:include -->
```

## Errors

- A `section=` that no heading has. The error lists the headings of the page.
- A `section=` of more than one heading.
- A heading that would be below level 6, and a `level=` that is not a number from 1 to 6.
- A file that does not end in `.md`, the page of the marker itself, and a page with no text.
- A `mount:` key or value that is not a clean relative path, a directory mapped to a file or the other way round, and two keys of one path.

For details, see [`docgen:include`](../reference/markers.md#docgeninclude).
