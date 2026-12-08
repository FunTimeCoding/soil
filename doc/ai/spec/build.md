# Build Spec

How Go binaries are built and installed with `gobuild`. Read it before
building a release, installing a tool, or touching how binaries are stamped.
`gobuild --help` lists the verbs and flags.

## Building and installing

`gobuild build` cross-compiles a command for Linux AMD64, Darwin ARM64 and
Darwin AMD64 into `tmp/<name>/<os>-<arch>/<name>`. `gobuild install <name>`
builds it for the host into `~/bin`; tools are installed that way rather than
with `go install`. Procfiles use `go run`.
`--module path[@version]` builds a command from another module at a released
tag.

`install` replaces a binary by writing beside it and renaming over it
(`system.ReplaceFile`). Overwriting in place goes wrong on both platforms:
macOS kills the next start of an overwritten binary, and Linux refuses to
truncate one that is running.

`gobuild stale` rebuilds every binary on the PATH whose repository sits beside
the current one and has a newer tag, or that carries no version at all - the
same list golint flags. Each builds from its repository's working tree, and
the first failure stops the run.

## The version stamp

Nothing is linked into a binary. Its version is Go's own build information,
read at runtime by `stamp.New()` in `pkg/stamp`: the version Go derives from
the tags, the revision, the commit time, the module and whether the tree was
dirty.

That information only exists when Go builds the command's package, so a build
names the package, not its `main.go` - a file build records no module and no
version control state. A build outside a git checkout fails unless
`-buildvcs=false` is passed; CI checks out with full history (`fetch-depth:
0`) so tags and revision are there.

## Build settings

Every build carries the `timetzdata` tag, so time zones resolve without the
host's zone files. CGO is off unless `--native` is given, which is why code
that must cross-compile uses pure-Go dependencies (`database.md`, Opening).
