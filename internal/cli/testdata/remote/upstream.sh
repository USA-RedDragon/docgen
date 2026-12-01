#!/bin/sh
# upstream.sh builds upstream.bundle, the git repository that the repo=
# markers of this fixture read. It has two commits on main:
#
#   v1.0.0  the files of ../repo, ../rust as rust/, ../settings as settings/,
#           and the files of upstream/ over them
#   main    the files of upstream-next/ over v1.0.0
#
# The commits have fixed names and dates, so the same files give the same
# SHAs. Each file is one that git tracks in this repository.
#
#   upstream.sh      Write upstream.bundle and the SHA of v1.0.0 in the
#                    upstream-sha entry of .docgen.yaml. Run it after a change
#                    to one of these files, then run docgen update.
#   upstream.sh OUT  Write the bundle to OUT alone. The tests use it to check
#                    that upstream.bundle is current.
set -eu

here=$(cd "$(dirname "$0")" && pwd -P)
top=$(git -C "$here" rev-parse --show-toplevel)
td=internal/cli/testdata
out=${1:-$here/upstream.bundle}
work=$out.work
rm -rf "$work"
mkdir -p "$work"

# put copies the files that git tracks under the directory $1 of the
# repository to the directory $2 of the work tree.
put() {
	git -C "$top" ls-files -- "$1" | while IFS= read -r f; do
		rel=${f#"$1"/}
		mkdir -p "$work/tree/$2/$(dirname "$rel")"
		cp "$top/$f" "$work/tree/$2/$rel"
		if [ -x "$top/$f" ]; then chmod +x "$work/tree/$2/$rel"; fi
	done
}

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=N0CALL GIT_AUTHOR_EMAIL=n0call@example.com
export GIT_COMMITTER_NAME=N0CALL GIT_COMMITTER_EMAIL=n0call@example.com
export GIT_AUTHOR_DATE=2026-01-01T00:00:00Z GIT_COMMITTER_DATE=2026-01-01T00:00:00Z

mkdir -p "$work/tree"
git init -q -b main "$work/tree"
put $td/repo .
put $td/rust rust
put $td/settings settings
put $td/remote/upstream .
git -C "$work/tree" add -A
git -C "$work/tree" commit -q -m "Release 1.0.0"
git -C "$work/tree" tag -a -m "Release 1.0.0" v1.0.0
put $td/remote/upstream-next .
git -C "$work/tree" add -A
git -C "$work/tree" commit -q -m "Start 1.1.0"
git -C "$work/tree" bundle create -q "$out" main v1.0.0
sha=$(git -C "$work/tree" rev-parse 'v1.0.0^{commit}')
rm -rf "$work"

if [ $# -eq 0 ]; then
	awk -v sha="$sha" '
		/^  [a-z-]+:$/ { entry = $1 }
		entry == "upstream-sha:" && $1 == "ref:" { sub(/ref: .*/, "ref: " sha) }
		{ print }
	' "$here/.docgen.yaml" > "$here/.docgen.yaml.new"
	mv "$here/.docgen.yaml.new" "$here/.docgen.yaml"
fi
