#!/bin/bash
# Partial go-api-parser run: only walks the listed packages (plus their deps,
# which the parser always extracts), for one arch by default.
#
# usage: partial-run.sh <go-src-dir> <out.json> <pkg> [<pkg>...]
#   e.g. partial-run.sh ~/github/go/src /tmp/sync.json sync
# env:   PARSER      parser binary        (default: go-api-parser)
#        PARSER_ARGS extra parser flags   (default: -arch linux-amd64;
#                                          set to empty for all arches)
#
# How: a throwaway GOROOT whose src/ is a mirror of <go-src-dir> made of
# symlinks. The parser's dir walk (os.ReadDir + IsDir) does not follow
# symlinks, so it only sees the real directories created for the listed
# packages (and their parent dirs), while `go list` still resolves the whole
# std tree through the symlinks. Source positions still begin with $GOROOT/.
# Everything but src/ is linked from `go env GOROOT`, as in gen.sh.
set -euo pipefail

src=$(realpath "$1"); out=$(realpath -m "$2"); shift 2
[ $# -gt 0 ] || { echo "no packages given" >&2; exit 2; }
parser=${PARSER:-go-api-parser}
parser_args=${PARSER_ARGS--arch linux-amd64}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
goroot=$work/goroot
mkdir -p "$goroot"
for e in "$(go env GOROOT)"/*; do
	[ "$(basename "$e")" = src ] || ln -s "$e" "$goroot/"
done
fsrc=$goroot/src

# make $fsrc/$1 a real dir whose entries are symlinks into $src/$1
realize() {
	local rel=$1 d=$fsrc/$1 e
	[ -L "$d" ] && rm "$d"
	[ -d "$d" ] && return
	mkdir -p "$d"
	for e in "$src/$rel"/* "$src/$rel"/.[!.]*; do
		[ -e "$e" ] && ln -s "$e" "$d/"
	done
	return 0
}

realize .
for pkg; do
	[ -d "$src/$pkg" ] || { echo "no such dir: $src/$pkg" >&2; exit 2; }
	prefix=
	IFS=/ read -ra parts <<<"$pkg"
	for c in "${parts[@]}"; do
		prefix=${prefix:+$prefix/}$c
		realize "$prefix"
	done
done

# shellcheck disable=SC2086
GOROOT=$goroot GOTOOLCHAIN=local "$parser" -src="$fsrc" -out="$out" $parser_args
