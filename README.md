# go-api-parser partial runs

A full `go-api-parser` run over the Go source takes about 15 minutes and
roughly 10 GB of memory. `partial-run.sh` runs it over only a few
packages, for one architecture, in a few seconds. Use it to reproduce
and test parser changes.

This branch has no shared history with the parser branches, so it can
be checked out as a separate worktree and used with any of them:

```bash
git worktree add ../go-api-parser-partial-run partial-run
```

## Usage

```bash
partial-run.sh <go-src-dir> <out.json> <pkg> [<pkg>...]
```

- `<go-src-dir>` is the `src` directory of a Go source checkout at the
  version you want, e.g. `~/github/go/src` (as `gen.sh` uses).
- Each `<pkg>` is a directory under it, such as `sync` or `crypto/x509`.
  The parser also extracts every dependency of these packages. Parent
  directories that contain Go files (`crypto` for `crypto/x509`) are
  walked too.
- `PARSER` is the parser binary to use (default: `go-api-parser` on
  `PATH`).
- `PARSER_ARGS` holds extra parser flags (default: `-arch linux-amd64`).
  Set it to empty to process all architectures; the cgo ones need zig.

To test the parser from the branch you have checked out:

```bash
go build -o /tmp/gap . && PARSER=/tmp/gap ../go-api-parser-partial-run/partial-run.sh ~/github/go/src /tmp/out.json sync
```

## How it works

The script creates a temporary GOROOT whose `src/` mirrors
`<go-src-dir>` with symlinks. Only the listed packages and their parent
directories are real directories. The parser's directory walk does not
follow symlinks, so it finds only those packages, while `go list` still
reaches the rest of the tree through the symlinks. Source positions keep
their `$GOROOT/...` form. The rest of the GOROOT is linked from
`go env GOROOT`, as in `gen.sh`.

The parser's own `go/types` comes from the toolchain that built the
parser binary, not from the `go` command used at run time. That can
change the output: Go 1.27 changed how methods of instantiated generic
types are reported.
