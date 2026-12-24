# The gates

What each gate asserts, what makes it apply, how it fails, and the
`.lateregate.yaml` keys that shape it. The full key reference is
[`configuration.md`](configuration.md).

`go tool lateregate list` prints the plan for the repository you are in:
every gate, and whether it runs, is skipped, is waived, or is folded into
another. `go tool lateregate <gate>` runs one.

| Gate | What it asserts | Applies when |
| --- | --- | --- |
| `fmt-check` | no tracked Go source is unformatted | git tracks a Go file |
| `modernize` | no code that a standard library call already covers | git tracks a Go file |
| `cgo-free` | no Go file imports `"C"` | git tracks a Go file |
| `otel-client` | no outbound HTTP client is built without a tracing transport | git tracks a Go file |
| `container-labels` | every package that imports testcontainers-go imports `reap`, which labels its containers | a package imports testcontainers-go |
| `license` | every source file carries the SPDX notice the repository declared | git tracks a file of a type the gate checks (`.go` unless `license.extensions` or `license.names` say otherwise); needs `license.spdx` |
| `spec-lint` | the spec tree agrees with itself and with its index | git tracks the spec directory (`spec.dir`, default `specs`) |
| `depcheck` | no build reaches a dependency nobody admitted | `depcheck.packages` names one |
| `registers` | no developer sentence in a string handed to a user-surface function | `registers.user_surfaces` names one |
| `platform-via-sdk` | no platform route outside the Go SDK, `latere.ai/x/sdk-go` | `platform_via_sdk.enabled` is true |
| `words` | no word on the organization's do-not-use list in what a model or a person reads | `words` names a place a model or a person reads |
| `identity` | the repository declares its identity role and holds that role's rules | always |
| `postgres` | the repository's Postgres role holds | always |
| `enum-go` | declared Go domains use named types, named members and exhaustive switches | `enums.go.types` names a domain |
| `enum-typescript` | declared TypeScript domains use native enums, named members and exhaustive switches | `enums.typescript` names a project |
| `tidy` | `go mod tidy` would change no tracked module | git tracks a `go.mod` |
| `actionlint` | actionlint at the pinned version finds nothing in the workflows | git tracks a workflow under `.github/workflows` |
| `action-pins` | every third-party action is the organization's one commit, with its version in the comment | git tracks a workflow under `.github/workflows` or an `action.yml` or `action.yaml` |
| `manifests` | every kustomization renders with kustomize at the pinned version | git tracks a kustomization that is not a Component |
| `rules` | every PrometheusRule passes promtool at the pinned version | a tracked YAML file holds a `kind: PrometheusRule` document |
| `frontend` | every named Bun package installs from its lockfile, then typechecks, tests, builds and runs its `e2e` script | `frontend.projects` names a package |
| `image` | every named container image builds, reports its version, stays under its size cap, holds no shell, and starts read-only and answers its probe | `image.images` names an image |
| `lean` | every Lake project builds with `lake build --wfail`, so no proof uses `sorry` | git tracks a `lakefile.toml` or `lakefile.lean` |
| `tla` | every TLA+ model passes TLC, and a model written to show a violation still shows it | git tracks a `.cfg` file beside the `.tla` it checks |
| `lint` | golangci-lint at the pinned version, against the shared config it renders first | git tracks a Go file |
| `vuln` | govulncheck at the pinned version finds no reachable vulnerability | git tracks a Go file |
| `suite` | `go vet`, then one run of the suite that holds the six properties below | git tracks a Go file; a waived `test` waives it |
| `e2e` | every suite named in `e2e` that runs on a push passes against the Postgres, MinIO and tools lateregate starts, and no test in it skips | an `e2e` entry runs on a push |
| `test` | `go vet` and the suite | folded into `suite`; skipped when git tracks no Go file |
| `race` | the suite under the race detector | folded into `suite` |
| `hermetic` | the suite passes with only the toolchain on `PATH` | folded into `suite` |
| `tempdir` | the suite leaves nothing behind under `TMPDIR` | folded into `suite`, unless `tempdir.command` names another runner |
| `containers` | the suite leaves no container behind | folded into `suite` |
| `cover` | every package clears the floor, not the repository average | folded into `suite` |

A gate that checks Go code has a subject only in a repository that tracks
Go. Every gate that reads tracked files takes the list from git NUL
separated, so a path with a space or a byte outside ASCII is read like any
other. With no tracked `.go` file, `fmt-check`, `modernize`, `cgo-free`,
`otel-client`, `lint`, `vuln`, `suite` and the six properties it folds skip
themselves with `tracks no Go file`, the way `tidy` skips with no `go.mod`,
and `check` passes over them. That is the shape of a repository whose code is
TypeScript, Dockerfiles or shell and whose only Go is the `go.mod` that pins
`lateregate`. `license` follows the file types it is told to check, so it
runs on a repository that declares `.sh` or `Dockerfile` whether or not it
has Go, and skips with `tracks no .go file` when it checks the default and
finds none. A `tempdir.command` for another runner keeps `tempdir` a gate of
its own in any language. Running a skipped gate by name still runs it.

The recipes are in the binary, so no repository carries its own copy of
one. `test` is `go vet ./...` then `go test ./...`; `race` sets
`CGO_ENABLED=1`; `cover` collects with `-coverpkg=./... -covermode=atomic`;
`lint` and `vuln` run their tools through `go run` at a version pinned in
this repository, so one release moves every repository to the same tool
versions.

## `suite` and the six gates it folds

`suite` runs the test suite once with every property on: `go vet ./...`,
then `go test -race -covermode=atomic -coverpkg=./...
-coverprofile=coverage.out ./...` with `CGO_ENABLED=1`, inside the
`tempdir` sandbox, on the `hermetic` PATH and under a `containers` run
label, then the coverage floor over the profile and the checks for
surviving temporary files and containers. Running the six properties
separately compiles and runs the suite six times to learn the same six
facts; `-race` already forces atomic coverage, and a sandbox, a stripped
PATH or a run label wraps whatever runs inside it.

A check on a laptop runs the suite over what changed since the default
branch: vet and `go test` read the changed packages and every package
whose build or tests import one, and the floor applies to the changed
packages. Every test that can reach a changed package is in the run, so
each changed package gets the figure the whole suite would give it. A
package the change reaches without touching is held to the coverage it
had at the base: the floor runs the same tests over the base, rebuilt
with `go test -overlay`, and measures in full any package that lost a
block. [`commands.md`](commands.md#untouched-packages) has the rule.

The suite also runs in each module `modules` lists, after the root
module's run and from that module's directory, with the same flags,
`PATH`, sandbox and waivers and the floor applied to that module's
packages. A module that fails does not stop the next, and the gate fails
if any did. `lint` runs in each too. A module is read whole: on a laptop it
runs when a changed file lies inside it, and its floor is the plain floor
over its packages. [`configuration.md`](configuration.md) has the
rules.

The first line of a failure names the property: `the suite is not
race-clean`, `the suite reached for docker, which is not on the stripped
PATH`, `the suite left 2 entries under TMPDIR`, `the suite left 3
containers behind`, `the suite's coverage is under the floor`.

The stripped PATH is a directory of links to `go` and `gofmt`, taken from
the toolchain's own `bin` directory, then the C toolchain shim under
`-race`, then the directories `hermetic.allow` names. The directory that
holds the `go` binary is not on it, since on Homebrew that is
`/opt/homebrew/bin` with hundreds of other tools beside it.

The race detector needs cgo, and cgo needs the compiler the toolchain
names in `CC` and the `as` and `ld` it calls. Under `-race` the stripped
PATH reaches them through a shim: a directory under the machine's `TMPDIR`
that links those three and nothing else, at the same path on every run. The
compiler's own directory stays off the PATH, since on Linux that is
`/usr/bin`, with `git` and `docker` in it. The `PATH=` line of the output
names the links and the shim and what each holds. Every flag is one the go command's test
cache accepts, so an unchanged package replays its result.

The plan marks `test`, `race`, `hermetic`, `tempdir`, `containers` and
`cover` as `FOLD`, and `lateregate` runs the suite in their place. A waiver
on one of them narrows the run instead of skipping it: a waived `race`
drops `-race`, a waived `hermetic` keeps the full PATH, a waived `tempdir`
runs outside the sandbox, a waived `containers` watches no container, a
waived `cover` keeps no floor, and a waived `test` waives the suite. The
suite's plan line says what is narrowed. Each of the six still runs by
name, `lateregate race`, for isolating one property.

## `cover`: a floor per package, not an average

An average lets a well-tested package carry an untested one and reports a
number nobody can act on: a repository at 90.4% overall passes an average
floor while two of its packages sit at 85.7% and 87.8%. The gate applies
the floor to every package.

A package that cannot clear the floor is exempted with a reason, and the
value in the map is the reason:

```yaml
cover:
  threshold: 90.0
  trim_prefix: github.com/latere-ai/yourrepo/
  exempt:
    internal/harness: >-
      shells out to a real binary; the covered paths are the injectable ones
```

An exemption with an empty reason fails the load. So does a profile that
covers no packages, and one where every package is exempt: a gate that
passes because it measured nothing stays green as the tree fills up.

A package with no test file at all produces no coverage records, so it is
absent from the profile, and a rule that reads only the profile clears it
by never measuring it. The gate lists the module's packages and fails on
the ones the profiles never mention:

```
MISS internal/notify                                 -  no coverage data
lateregate: 1 package(s) produced no coverage data, so the floor never
applied to them: internal/notify
```

A package that declares no function with a body is left out of that list.
The tool instruments statements, so such a package produces no data however
it is tested. A package that has no tests on purpose is exempted like any
other, with the reason attached.

Go source under a `node_modules` directory is left out of the floor, of the
profile's rows and of that list alike. `./...` reaches it, a JavaScript
package is free to ship it, and no test of the repository runs it, so
without the rule the gate would pass on a runner and fail on every
workstation with the frontend's dependencies installed.

Repeat `-profile` for a repository whose coverage is split across test
tiers. The tiers merge as a union rather than a sum: with `-coverpkg` the
same block appears in every tier that built it, so a service whose logic
sits behind a database boundary gates on the combined figure instead of on
whichever tier ran last.

```make
cover:
	go test ./... -covermode=atomic -coverpkg=./... -coverprofile=out/unit.out
	go test ./... -covermode=atomic -coverpkg=./... -coverprofile=out/integration.out -tags=integration
	@go tool lateregate cover -profile=out/unit.out -profile=out/integration.out
```

## `hermetic`: tests that depend on the machine

A test that shells out to a tool installed on the developer's machine
passes there and fails on a runner that lacks it, or that has it without
the privileges the test assumed. `hermetic` runs the suite with `PATH`
reduced to a directory of links to `go` and `gofmt`, taken from the
toolchain's own `bin` directory, then the C toolchain shim under the race
detector, then the directories `hermetic.allow` names. It does not put the
directory that holds the `go` binary on `PATH`, because that directory can
hold many other tools. A test that calls a tool which sat beside `go`
fails until the repository adds that tool's directory to `hermetic.allow`.
If your tests need a system tool, name its directory, which makes the
dependency visible instead of ambient:

```yaml
hermetic:
  allow: [/usr/bin, /bin]
```

Start with `allow: []` and add only what fails.

## `tempdir`: tests that fill the disk

A test that makes a directory under `TMPDIR` and does not remove it leaks
it for the life of the machine. The suite passes, coverage passes, and the
first symptom is a full disk. The common cause is a tool built once for a
whole package: it cannot live in a `t.TempDir`, because the testing
package removes that when the first test that asked for it returns, so the
test uses `os.MkdirTemp`, whose removal has to be written by hand and
often is not.

`tempdir` points `TMPDIR`, `TMP` and `TEMP` at an empty directory, runs
the suite, and fails on whatever is still there:

```
  nanogo-corpus3529420610 (790.2MB)
  nanogo-audit774067360 (46.8MB)
lateregate: 2 entries survived the test run, 837.0MB in all
```

The check is dynamic rather than a source scan because the leak is a
property of the process tree. A suite that shells out to a compiler, a
container runtime or a package manager leaks through those too, and
reading the caller's source never finds it. That is also why it is not
specific to Go:

```yaml
tempdir:
  # Whatever runs your suite. Default: go test ./...
  command: [pytest, -q]
  allow:
    go-build: >-
      a `go build -work` under test, which keeps its work directory on purpose
```

Name the command that exercises the most code. A leak the gate never runs
is a leak it reports as absent, and the slow suites are the ones that
build caches worth gigabytes.

Two behaviors to know. An empty sandbox that was never written to fails
rather than passes: a suite launched through a wrapper that resets the
environment would otherwise score perfectly having proved nothing. And
when the suite fails and also leaks, the leak is the verdict, because a
red suite gets re-run while a leak that only surfaces on a green one is
never seen.

The sandbox is one directory per checkout and user on a machine, at the
same path on every run, and runs of one checkout take turns through a
file lock beside it. Its name carries a hash of the checkout's absolute
path, so two checkouts whose directories share a name do not share a
sandbox or a lock, and each warms its own test cache once. The go command keys a cached test result on the
`TMPDIR` the test read, so a fresh directory per run would rerun every
package that makes a temporary directory on every push; the fixed one lets
an unchanged package replay its result. A run whose packages all replay
still counts as having used the sandbox, because the go command makes its
build directory there on every invocation. On a platform without `flock`
each run makes a directory of its own instead.

A leaked entry is reported once by the test result that made it, and the
go command replays that result from its cache on the next run, which
creates nothing and so passes. To keep the leak visible, a run that left
something behind (an entry under `TMPDIR` or a container) records it beside
the lock, and the runs after it add `-count=1` to `go test` so every
package runs again. The first run that leaves nothing turns the cache back on. The
output says when the cache is bypassed. With no `flock` there is no shared
sandbox and nothing to bypass.

The sandbox is removed at the end of every run. A tree a test left
read-only, such as a Go module cache downloaded without `-modcacherw`, is
made writable first and then removed; one this user cannot remove is named
with the `chmod` that fixes it. Ctrl-C or `SIGTERM` during `suite` or
`tempdir` releases the sandbox and removes the run's leftovers (under
`suite`, the containers carrying the run's label too), then exits 130 or
143.

## `containers`: tests that fill the engine

A test helper that starts a container once per test binary stops it from
`TestMain`, after `m.Run` returns. A binary that panics on `-timeout`, is
killed or is interrupted never gets there, a package with no `TestMain`
never stops it, and a container that failed its start is returned with the
error and dropped by a helper that keeps it only on success.
testcontainers' reaper, Ryuk, removes such containers where it can start,
and on Podman it cannot: Podman refuses to create the network named
`bridge` that Ryuk asks to join. Without it each leaked container runs
until somebody removes it by hand, and a few hundred of them exhaust the
engine's memory.

The gate and the helper share a contract of two labels, and the helper's
half is the package `latere.ai/x/ci-gate/reap`:

```go
_, _ = reap.Sweep(ctx)
ctr, err := postgres.Run(ctx, image, testcontainers.WithLabels(reap.Labels()))
if err != nil && ctr != nil {
	_ = ctr.Terminate(ctx)
}
```

`reap.Labels` marks the container with its owner, `<pid>@<host>`, and with
the `lateregate` run in `LATEREGATE_RUN` when there is one. A network the
helper makes takes the same labels, `network.WithLabels(reap.Labels())`.
`reap.Sweep` removes each labeled container, and then each labeled
network, whose owner on this host has exited. It never judges by age, so
it is safe while other suites on the machine are using theirs. Inside a
`lateregate` run it also leaves alone whatever carries that run's own
`LATEREGATE_RUN` label: the run's check names it after the suite ends, so a
container a package leaks is reported by the suite and not removed by a
package that starts later.

Around `go test`, the gate does the same sweep, names the run, and after
the run removes every container and network still carrying the run's
label:

```
  removed 0c4e5a1f2b3d postgres:17-alpine, which an exited process left
  ...
  7d1f0e9a8b2c postgres:17-alpine (running)
lateregate: the suite left 1 container behind after its tests exited, removed now; a test that starts a container stops it on every path, a failed start included
```

What the opening sweep removes fails nothing: it was another run's leak. A
removal the engine refuses during that sweep is printed as a warning and
the watch still starts. A run killed along with its gate, or a bare `go test`, leaves its containers
to the next sweep on the machine, in any repository.

The run label is read with `syscall.Getenv`, because the go command keys a
cached test result on each variable the test reads through `os`, and a
label that changes every run would keep every package that starts a
container from replaying.

The engine is the one the clients find: `DOCKER_HOST` when it is set, and
only it; else a unix `docker.host` in `~/.testcontainers.properties`; else
the default sockets, `/var/run/docker.sock`, Docker Desktop's per-user
socket under `~/.docker/run` and rootless Podman's under
`$XDG_RUNTIME_DIR/podman`. With no engine the gate reaches, it says so and
claims nothing either way, because it cannot tell whether the suite started
a container. It names the engine it skipped when the setting is a TCP or
SSH host, which the gate does not watch, and otherwise lists the places it
looked.

## `container-labels`: the helper keeps its half

`containers` sees only what carries the labels. A helper that starts
containers without `reap` leaks them exactly as before, and the suite
still reports that it left nothing behind. `container-labels` holds the
helper's half: every package that imports a testcontainers-go package
also imports `latere.ai/x/ci-gate/reap`.

```
  internal/testdb/testdb.go:20: imports github.com/testcontainers/testcontainers-go, and no file of the package imports latere.ai/x/ci-gate/reap
lateregate: 1 package imports testcontainers-go without reap, so no sweep and no suite sees the containers it starts; label each container and network with reap.Labels() and sweep with reap.Sweep(ctx)
```

A package is a directory, test files included: a test that starts its
container with no helper does it from a `_test.go` file, and an external
`_test` package shares the directory of the package it tests. The scan
reads the tree the way `./...` does, so it skips `testdata`, `vendor`,
and directories whose names start with `.` or `_`. It also skips
`node_modules` and any directory holding a `.git` entry: a nested
checkout, such as an agent's worktree, is another repository with its own
gate. The gate applies once a package imports testcontainers-go, and is
skipped with that reason before.

It checks the import, not the call. It cannot follow labels through
option slices and helpers, so it does not prove that every container is
labeled. A package that imports `reap` and starts a container without
`WithLabels(reap.Labels())` passes, and so does `import _` of `reap`. A
package that imports testcontainers-go only for a type owes the import
too. Such a package has no reason to call `reap`, and Go refuses an
unused import, so it goes through the helper instead. A container
started some other way, through a raw Docker client or `docker run`, is
outside this gate.

## `license`: the terms on every file

A `LICENSE` at the root binds whoever clones the repository and reads it.
Code also travels without it: pasted into an issue, vendored into another
tree, walked by an SBOM scanner. Every one of those routes drops the root
file, and a prose notice ("Licensed under the MIT License.") is not
machine-readable either. The gate puts an SPDX identifier on every file.

```yaml
license:
  spdx: AGPL-3.0-or-later
  holder: Latere AI
  # Unset means .go. List what this repository actually ships.
  extensions: ['.go', '.ts', '.tsx', '.mjs', '.sh']
  # For the files that have no extension.
  names: [Makefile, Dockerfile]
  skip: [dist]
```

The notice is the first two lines and then a blank one, in whatever marker
the file type comments with:

```go
// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package audit decides what a paper released.
package audit
```

A script keeps its shebang on line 1, because the kernel only honors it
there, and the notice moves below:

```sh
#!/bin/sh
# SPDX-FileCopyrightText: 2026 Latere AI
# SPDX-License-Identifier: AGPL-3.0-or-later

set -eu
```

`lateregate license -w` writes the notice on every checked file that has
none, from the declaration and nothing else, and leaves a file whose notice
disagrees with the declaration to a person. Adoption is the declaration,
one run of `-w`, and one commit.

`spdx` and `holder` have no default, and a repository that runs the gate
without them gets an error rather than a pass. That is the opposite of every other gate
here: an identifier guessed on your behalf and printed into every file is
worse than none. For the same reason the gate does not infer the
identifier from `LICENSE`. It does read the file: the declaration is
checked against the text through a fingerprint per identifier (`MIT`,
`Apache-2.0`, `AGPL-3.0-only`, `AGPL-3.0-or-later`), so a root file that
says MIT under an `Apache-2.0` declaration fails, naming both. An
identifier with no fingerprint fails too, until one is added to the table.

Two details the check enforces. The blank third line is part of it: in Go
a comment block touching `package` is the package documentation, so an
unseparated notice puts the license at the top of every page on
pkg.go.dev. And the year is a pattern, `2026` or `2024-2026`, not a fixed
value, so the gate does not go red every 1 January; a year before 1970 or
after next year, or a range that runs backward, fails.

The gate checks the files git tracks, outside `node_modules`, `vendor` and
the `skip` list, so a git-ignored build output is never read.

A file type the gate has no comment marker for is rejected when the config
loads, not skipped during the scan. The Go marker is a legal comment in
most languages, so scanning with the wrong one finds nothing and reports a
clean pass over files nobody checked.

## `spec-lint`: the spec tree and its index

A status column in an index that disagrees with the specs is worse than no
column, because a reader trusts it. The gate holds the index and the specs
to each other.

```yaml
spec:
  dir: specs
  status: [draft, partial, complete]
  require: [title, status]
  index: specs/README.md
  wikilinks: true
```

It checks that frontmatter parses, required keys are present and
non-empty, each status comes from your vocabulary, `depends_on` edges
resolve, the graph is acyclic, every spec appears in the index with the
status it claims (compared exactly when `spec.status` is set, ignoring
case when it is not), and `[[wikilinks]]` point at something, an alias
(`[[002-b|text]]`) or a heading (`[[002-b#design]]`) included.

Two rules are off unless you ask for them, because both encode a
convention rather than plain hygiene:

```yaml
spec:
  numbered: true
  started: [dispatched, in_progress, testing, complete]
  settled: [complete, superseded]
```

`numbered` requires every file to be `NNN-name.md` and no two to carry the
same number. Reuse is the half that matters: a number is what an index
row, a wikilink and a commit message all resolve through, so handing a
deleted spec's number to the next one silently repoints every citation
that already exists.

`started` and `settled` turn `depends_on` from a note into an ordering. A
spec at a started status whose dependency has not settled was built
against a design that was still moving, and the tree then records an
ordering that never happened. Both vocabularies are yours; `started`
without `settled` is refused at load, because no dependency could ever
close and the gate would fail on everything.

The rule runs only when `started` is set, and Latere's repositories leave
it unset: there a spec's status records its own acceptance criteria, and
review, not the gate, holds the order `depends_on` states. `settled` alone
is accepted, and the [`identity`](#identity-the-familys-identity-shape)
gate reads it to skip a settled spec as a record.

A third rule files the specs that are finished:

```yaml
spec:
  archive:
    dir: .archive
    statuses: [complete, superseded, abandoned]
```

A spec at a terminal status belongs in `specs/.archive/`, and a spec at
any other status belongs beside the ones still being written. Both
directions are checked: the first catches a spec that finished and nobody
moved, the second a spec retired while its work was still open.

Turning it on is also what makes the archive visible at all. Without it a
subdirectory is never read, and statuses inside it drift into free text
because the vocabulary check never sees them. Archived specs are parsed,
held to `require` and to the same `status` vocabulary, and resolved for
`depends_on` and `numbered`. They are not held to the rules that describe
work in progress (sections, markers, registers), because a record written
before a rule existed cannot satisfy it without rewriting history.

`statuses` must be a non-empty subset of `status`, refused at load like a
`started` value the vocabulary does not list. There is no default: what is
terminal is your tree's decision, and `implemented` can mean "shipped,
follow-on work outstanding" in one tree and "done" in another.

Whether the index covers the archive is read off the table rather than
configured. An index holding at least one archive row is an index of the
whole tree and must hold them all; one holding none is an index of the
live work and is asked for nothing.

An index row into the archive is checked for resolution, not for its
status cell. That cell says where the spec went (`archived (superseded)`
against a frontmatter that says `superseded`), which is a different claim.
A row linking into any other subdirectory is left alone, the same way a
`depends_on` edge into another repository is.

### A spec tree with subfolders

By default the gate reads the files directly in `spec.dir`. A tree that
sorts its specs into folders sets `nested`:

```yaml
spec:
  nested: true
  archive:
    dir: .archive
    statuses: [archived]
```

The spec directory and the archive are then read recursively, apart from
directories whose name starts with a dot. A folder `x/` beside `x.md` holds
the children of `x.md`. A spec is named by its path below `spec.dir`, such
as `cloud/platform/store.md`, and keeps that name when it moves to the same
path below the archive. One path on both sides is a problem.

- **`depends_on`** may be written from the repository root
  (`specs/cloud/platform.md`), from the spec directory (`cloud/platform.md`)
  or into the archive. It resolves whether the spec is live or archived, so
  archiving a spec breaks no edge. An edge inside the tree that resolves to
  nothing is a problem. One that starts with `..`, or with a folder this tree
  does not have, belongs to another repository and is left alone.
- **`numbered`, `scoped_ids` and `wikilinks`** read base names, and a wikilink
  may give the path instead. A number is unique across all folders and the
  archive.
- **The index**'s links are relative to the index file, and a row that points
  inside the tree must resolve. A spec is listed when it has a row or when a
  spec it sits under has one, so a row for `cloud/platform.md` covers
  `cloud/platform/store.md`. A child with its own row is still held to its
  status. Archived specs may also be listed in a table with a `Spec` column
  and no `Status` column.

The index is one file: exclude a `README.md` in a subfolder by its path
(`exclude: [cloud/README.md]`), since a live file with no frontmatter stops
the run. A tree whose specs are all in subfolders fails with an error that
names the setting until `nested` is set.

### Further rules

Further rules are available for trees that want them: closed vocabularies
for other frontmatter keys, keys a status requires, required sections
overall and by status, spec-scoped identifiers, table well-formedness, an
identifier register one spec defines and others cite, and a status marker
paragraph. [`configuration.md`](configuration.md) lists each key.
Conventions beyond those stay in your repository.

## `lint`: golangci-lint against a rendered config

golangci-lint has no configuration inheritance: its v2 schema rejects an
`extends` key, so a shared config cannot be referenced, only produced.
Before every run, `lint` renders `.golangci.yml` from the module path and
the repository's `.lateregate.yaml` and writes it to the repository root,
where editors look for it. It is not committed: regenerating on every run
makes drift impossible, where a committed copy only makes drift
detectable. Gitignore it; the gate refuses to write over a tracked file.
`lateregate golangci` renders it without linting.

The linter runs with `--allow-parallel-runners`, so a lint in another
checkout neither waits for this one nor fails it. A check on a laptop
lints the packages the change touches and every package that imports
them, since a changed signature leaves its findings in the callers, and
skips the gate when the change touches no package.

Beyond the standard linters the shared set turns on the ones that catch
bugs rather than style: `bodyclose`, `errorlint`, `nilerr`,
`sqlclosecheck`, `rowserrcheck`, `noctx`, `contextcheck`, `errchkjson`,
`durationcheck`, `copyloopvar`, `unconvert`, `wastedassign`. Four settings
close common holes:

- **Nothing is truncated.** `max-issues-per-linter` and `max-same-issues`
  are both zero. The default turns a list of twenty findings into a list
  of three and hides the rest until the first three are fixed.
- **Every vet analyzer runs.** Enabling the set by name means a toolchain
  that adds an analyzer ships it disabled. `fieldalignment` and `shadow`
  are off by judgment: one trades readable structs for memory layout, the
  other flags idiomatic `if err := f(); err != nil`.
- **Type assertions are checked.** A dropped second result panics on
  exactly the value the assertion was written to handle.
- **The standard library choices are fixed**: `io/ioutil`, `math/rand`,
  `log` and `github.com/pkg/errors` are denied, each with the replacement
  named. `log/slog` is allowed explicitly, since depguard matches by
  prefix.

Log-trace correlation is on by default for every package, as sloglint's
`context: scope`: where a context is in hand, a slog call must use the
`*Context` variant, so the OpenTelemetry bridge can attach a trace and span
id to the record. `golangci.sloglint.request_paths` narrows it to the
packages that serve requests, `exempt` removes paths inside those, and
`context: all` requires the variant everywhere in scope.

A repository adds to the set through `golangci.extra`, which merges over
the shared document. `linters.enable` appends, so adding a linter means "as
well as", never "instead of". An `extra` that removes or weakens anything
in the shared document (a `linters.disable` entry, a shorter deny list, a
check switched off) is refused, naming what it removes. Exclusions read
the other way round: an exclusion list in `extra` replaces the shared one,
and leaving a shared exclusion out makes the bar stricter. A new excluded
path, or a new exclusion rule that turns off a shared linter where no
shared rule with the same selectors already does, is refused. An exclusion
of a linter the repository enables itself is its own to scope. Layering
rules, which are facts about one service's directories, belong there:

```yaml
golangci:
  extra:
    linters:
      settings:
        depguard:
          rules:
            below-transport:
              files: ['**/internal/store/**']
              deny:
                - pkg: net/http
                  desc: the storage layer sits below transport
```

A repository that cannot use the shared config says so with a reason, and
the gate then leaves its committed file alone:

```yaml
golangci:
  own: >-
    vendored third-party tree with its own lint history
```

A declared exception that points at no file fails, because a repository
that lost its config and did not notice is the case the field exists to
catch.

The pre-push hook runs the same linter over the packages a push changes;
see [`commands.md`](commands.md#the-pre-push-prepush).

## `modernize`: fixers that cannot pass silently

`modernize` runs `go fix`'s modernizers and fails on any change they would
make. Turning a fixer off is a decision:

```yaml
modernize:
  disable: [newexpr, errorsastype]
```

That list is the default, because both fixers emit code that does not
compile or that half-applies. `go fix` rejects an unknown `-name=false`, so
if the toolchain drops a fixer you named, the flag would be refused and
the check would report green over a gate that never ran. `lateregate`
verifies each fixer still exists before trusting the flag, and fails if
one is gone. When `go fix` exits with an error and no patch, the gate
passes only if its error is a build or type-check error, which the `suite`
reports; any other failure of `go fix` fails the gate with its message.

## `cgo-free`: no `import "C"`

No Go file imports `"C"`. The gate reads the source rather than trusting
one build, because a file can import `"C"` behind a build tag this
platform does not select: the promise a repository that ships static
binaries or cross-compiles makes is that no supported build reaches cgo.
It reads the Go files git tracks, not a directory walk, so it fails
outside a git checkout. It reads the imports with the Go parser, so any
spelling of `import "C"` counts: alone, in a block, renamed, blank or
followed by a comment. A file it cannot parse fails the gate, since it
cannot tell whether that file imports `"C"`. `cgo_free.skip` names
directories the scan does not enter, besides `testdata` and
`node_modules`.

## `otel-client`: a distributed trace stays connected

These shapes of outbound call lose the trace, all silently:

- an `http.Client` literal with no `Transport` field;
- `new(http.Client)`;
- a zero `var c http.Client`;
- any use of `http.DefaultClient`;
- the helpers `http.Get`, `http.Post`, `http.Head` and `http.PostForm`,
  which send on `http.DefaultClient`.

```go
c := &http.Client{Timeout: 5 * time.Second} // no Transport
http.DefaultClient.Do(req)
resp, err := http.Get(url)
```

Each one calls out on the standard library transport, so no client span
is recorded and no `traceparent` header is sent. The service on the other
end opens a fresh trace rather than joining the caller's. Nothing fails
and nothing is logged; the gap shows up later as a trace that stops at a
boundary.

Instrument the client instead, and the downstream spans join the caller's
trace:

```go
c := &http.Client{Timeout: 5 * time.Second, Transport: otel.Transport(nil)}
c := otel.HTTPClient()
resp, err := otel.HTTPClient().Do(req) // instead of http.Get(url)
```

The scan reads the Go files git tracks, not a directory walk, and fails
outside a git checkout. It parses each file rather than matching text. A `Transport` field
several lines below the opening brace still counts, a comment explaining
this rule does not trip the gate, and `Timeout: cfg.Transport.Timeout`
does not pass for a `Transport` field. Test files are excluded: a test
dialing an httptest server has no trace to continue.

A build-tagged harness that deliberately uses the standard library can be
named:

```yaml
otel_client:
  skip: [cellae2e]
```

Keep that list short. A directory skipped here is one whose outbound calls
nobody is asserting anything about.

## `depcheck`: dependencies somebody admitted

A subtree that promises a small footprint loses it on the next `go get`
that pulls in one more import, and nothing else notices. For each package
it names, `depcheck` takes the build list with `go list -deps` (what the
build actually reaches, not what `go.mod` could reach, so a pinned tool
does not count), drops the standard library and the module's own
packages, and fails on any import path no allow prefix admits. Each
package carries the decision behind its list, and each allowed prefix
carries its reason:

```yaml
depcheck:
  packages:
    example.com/yourrepo/cmd/server:
      decision: the server reaches the standard library and the shared module only
      allow:
        latere.ai/x/pkg: the shared library
        go.opentelemetry.io: the telemetry SDK
```

A prefix rather than an exact package, because a dependency's own
subpackages are its business. `depcheck.platforms` lists the
`GOOS/GOARCH` pairs the build list is taken on; empty is the host's own
platform, so a dependency reached only on another platform needs that
platform listed.

## `registers`: the developer's sentence stays off the user's surface

Every sentence a product emits is written for one reader: the user, the
contributor, or the developer debugging a running system. The rule is
[docs/writing/registers.md](https://github.com/latere-ai/pkg/blob/main/docs/writing/registers.md)
in `latere.ai/x/pkg`. The leak that survives review most often is a
developer sentence handed to the function that writes the user's error:

```go
api.WriteError(w, "deploy_failed", "apply Deployment tenant-p-3f2a/api: store.Deploy not found")
```

The user cannot act on any of that, and the developer detail belongs in a
separate field shown on request. Which functions are user surfaces is the
one part no shared rule can know, so the repository names them:

```yaml
registers:
  user_surfaces: [internal/api.WriteError, cmd/latere.errorf]
```

The gate parses each non-test Go file git tracks, finds calls to those
functions by import path and name, and reads every string literal in their
arguments, including one nested in a `fmt.Sprintf` or a concatenation. It
also reads the package-level string constants the arguments name, in the
same package or in another package of the module, so a message held in a
constant is read where it is passed. A call through a versioned import
path, such as `example.com/lib/v2`, is matched by the package's name. It
fails outside a git checkout. Four tells
fail it: a Go import path (`latere.ai/x/pkg/httpjson`; a URL is a page and
passes), a package-qualified identifier (`store.Deploy`, `pgx.ErrNoRows`),
a Kubernetes kind followed by an object name (`Deployment
tenant-p-3f2a/api`, `pods "api-7d9c"`; `Service unavailable` is a sentence
and passes), and a file path (`/etc/latere/config.yaml`,
`~/.config/latere/token`, `handler.go:42`; a bare `latere.yaml` is the
file the user edits and passes).

A surface may be written relative to the module or as a full import path.
Only package-level functions are matched, because the scan reads no type
information; name the function the user's output goes through. A surface
that no file calls fails the gate rather than reporting clean over
nothing, so a typo in the name is a failure and not a silently disabled
check. Review still carries the tells no pattern can, such as a hint with
no action.

## `platform-via-sdk`: a client reaches the platform through the SDK

A client of the Latere platform makes its calls through the Go SDK,
`latere.ai/x/sdk-go`, which holds the platform's routes, its error
envelope, its retries and its pagination once. A client that writes a
route itself keeps a second copy, and the copy drifts from the SDK when
the API changes. In a repository that turns the gate on, each of these
fails it:

```go
const Agents = "/v1/agents"                    // a platform route in a string
path := platform.Agents + "/sessions/" + id    // a route built from a prefix constant
req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/account/wallet", nil)
```

Each finding names the file, the line and the route, with `{}` for a part
the source does not fix, and what to use instead:

```
  internal/chat/sessions.go:42: platform route /v1/agents/sessions/{}/fork in a string; use ForkSession in latere.ai/x/sdk-go/agents
  internal/chat/wallet.go:17: platform route /v1/account/wallet/checkout in a string; add it to latere.ai/x/sdk-go
```

The instead-clause names the SDK call when the gate's table of the SDK's
calls has the route, and otherwise says the call belongs in the SDK. The
table follows the SDK's v0.7.0 release, and names the memory package's
calls for the routes under `/v1/account/memory`, such as `UpdateSettings`
for `/v1/account/memory/settings`. A capability's base path, alone or
followed by a path the source does not fix, names the capability's
package, and so does `/v1/account/memory`.

A string names a platform route when its value starts with `/v1/` and a
segment the platform origin serves: `account`, `agents`, `apps`,
`connections`, `environments`, `evals`, `models`, `parsing`, `repos`,
`shares`, `storage` or `web`. The route may follow a scheme and
`api.latere.ai`, or a part the scan cannot know, such as a base URL read
from configuration. These pass: a local service's own `/v1/status`,
`https://example.com/v1/agents`, a sentence that mentions a route, and a
bare base URL, `https://api.latere.ai`, handed to the SDK's
configuration.

The value is read from the source through literals, `+`, `string(...)`,
the module's own constants in any package, and `fmt.Sprintf`, `Errorf`,
`Printf` and `Fprintf` with a constant format. A prefix constant is a
finding where it is declared and wherever a route is built from it. A
request built with `net/http` (`NewRequest`, `NewRequestWithContext`,
`Get`, `Head`, `Post`, `PostForm`) or a `url.URL` literal fails when its
URL is a platform route, or names `api.latere.ai` on any path. The scan
follows constants, not variables: a route that reaches a request through
a variable is reported where the string is written.

The gate reads the Go files git tracks, not a directory walk, and fails
outside a git checkout. Test files are not read, nor `testdata`, `vendor`,
`.claude`, `node_modules`, the SDK's own module (a directory whose `go.mod` declares
`latere.ai/x/sdk-go`), or the directories `platform_via_sdk.skip` names.

Turn the gate on, and write down each route that is not a call to the
platform, with why:

```yaml
platform_via_sdk:
  enabled: true
  allow:
    /v1/models: a local inference server this tool starts serves the same path
```

An entry covers its route and the routes under it. An entry that no
finding needs fails the gate, so the list holds only the exceptions
something still uses. There is no line marker: every exception lives in
`.lateregate.yaml` with its reason.

## `words`: what a model or a person reads keeps to the do-not-use list

The binary carries the organization's do-not-use list,
[`internal/words/do-not-use.yaml`](../internal/words/do-not-use.yaml):
the words that what a model or a person reads does not use, each with the
readers it is banned for (`model-facing`, `person-facing`,
`spec-overview`), the forms matched, the reason and the words to write
instead. Operating-system and process jargon such as `spawn`, `thread`,
`kill` and `lease` is out of tool names, tool descriptions, screens and
spec overviews; the words that name a screen's mechanism, such as `offer`
and `allowance`, are out of screens. The list is embedded, so the gate
reads the same words on a laptop and on a runner, and a repository takes
a change to it by bumping its pin.

A repository turns the gate on by naming the places each reader reads:

```yaml
words:
  model_facing: [prompts/tools/*.md]          # tool descriptions and other text a model reads
  person_facing: [frontend/src/i18n/en.ts]    # the string files a person reads
  spec_overview: true                         # each spec's title and Overview section
```

A glob is slash-separated segments, each matched like `path.Match`, and a
segment of `**` matches any number of directories, none included:
`prompts/**/*.md` reads `prompts/a.md` and `prompts/x/y/a.md` alike. Only
files git tracks match, so a scratch file or an ignored directory is read
on no machine, and the gate fails outside a git checkout.

What each reader reads:

- **`model_facing`**: every file a glob matches, and the file's name,
  before a `-vN` suffix and the extension, as the name of the tool the
  file describes: `prompts/tools/spawn-v1.md` is the tool `spawn`. Of the
  versions of one tool in one directory only the highest `-vN` is read: a
  released description is kept byte for byte so a replay sends it again,
  and is not offered once the next version ships. A repository that still
  offers an older version, as a second description of the same tool,
  names it in `older_versions`, and an entry that keeps no older version
  fails the gate:

  ```yaml
  words:
    model_facing: [prompts/tools/*.md]
    older_versions: [prompts/tools/read-v4.md]   # read is offered as v4, and as v5 where PDFs parse
  ```
- **`person_facing`**: every file a glob matches.
- **`spec_overview`**: each spec in `spec.dir` apart from the files
  `spec.exclude` names, for its frontmatter `title` and its `## Overview`
  section up to the next heading of the same level or higher. The archive
  and other subfolders are not read, also with `spec.nested`.

In a source file (`.go`, `.ts`, `.tsx`, `.js`, `.jsx`, `.mjs`, `.cjs`,
`.json`) only the strings are read, not the code, the comments or an
object's keys, so a message catalog's `'offer.ask'` key is not a hit and
its value is. A placeholder such as `{name}`, an escape and a template
literal's `${...}` are not read; nor, in any file, a template action,
`{{...}}`; nor, in a spec, a link's target or a wikilink's file name:
`[[013-threads-and-subagents]]` names a file, and of `[[033-x|the
graph]]` only `the graph` is read.

Each form is matched as whole words, case-insensitively. A word is a run
of letters and digits, and a lowercase letter followed by an uppercase
one starts a new word, so `spawn_agent` and `spawnAgent` hold `spawn` and
`respawn` does not. A form of several words, such as `held call`, matches
across spaces, hyphens and underscores, never across punctuation. There
is no stemming: the list writes each inflection it bans.

Each finding names the file and the line, or the file alone for a tool
name, the word as written and the list's word, the reader, the reason and
the words to write instead. Every hit of one word on one line is one
finding:

```
  prompts/tools/spawn-v1.md: "spawn" in the tool name: Operating-system jargon for making a process. The tool that starts another agent is Agent, the name models know from Claude Code; prose says start. Prefer: Agent, start.
  prompts/tools/edit-v2.md:13: "thread" 4 times in model-facing text: As a product noun, a thread is a process's unit of execution. ... Prefer: agent, conversation.
  frontend/src/i18n/en.ts:912: "offered" (offer) in person-facing text: Narrates the agent's mechanism. Say what the person set up, and when. Prefer: suggest, you set this up.
```

Write down each word that stays, with why:

```yaml
words:
  allow:
    - text: thread.started
      reason: the event type on the wire, which stored logs and clients read
    - text: lease
      path: specs/031-*.md
      reason: the external harness's lease is the API's own name for it
```

A `text` that is a list word covers every form of it; a longer text
covers only the hits written inside it, as whole words, so a wire name
stays without the list losing the word. A `path` is a glob, matched
against the path from the repository root, that limits the entry to
those files. Every entry has a reason and a text, a path or both, and an
entry no hit needs fails the gate. There is no line marker.

A repository with words of its own adds them in a file of the same
shape, a `do_not_use` key, named relative to the repository root or
absolutely:

```yaml
words:
  vocabulary: docs/do-not-use.yaml
```

Its items are held to the rules the embedded list keeps: a word, its
readers, a one-line reason and the words to write instead, no word twice,
and one written form per word per reader. A word or a form the embedded
list already carries fails, since one hit would then have two reasons.

The gate fails rather than passing over nothing: a glob that matches no
file, which includes one that only an ignored or untracked file satisfies,
`spec_overview` over a directory with no spec, and a
`words.vocabulary` that names a missing file or a file with no
`do_not_use` list.

## `identity`: the family's identity shape

The identity decision the Latere repositories share: the issuer issues
identity and membership; an open core verifies one token, forwards every
claim, and asks one authorizer; a service verifies that the audience is
itself and decides from its own state; nobody calls the issuer while
serving a request; there is one hop mechanism and no delegation inside a
token; and access is by role. This gate runs those rules on every push.
Every repository declares which layer it is:

```yaml
identity:
  role: core                  # issuer | core | platform | service | bff | client | none
  audience: cella             # what a token addressed here carries; core, service, platform
  config_prefix: CELLA        # the prefix of the deployment variables; core
  api_group: cella.latere.ai  # the group this core writes its own manifests under; core
  claims_passthrough: [internal/auth/claims.go]   # the files of a core that may name a claim
  skip: [deploy/prod]         # paths the scans do not enter
  overlays: [deploy/prod]     # the paths holding one company's own overlay; core
```

`none` is a library or a tool. It is a declared role and not an absent
one: a repository with no block fails the gate, and `contract` reports the
missing block the way it reports a missing hook. The role then selects the
rules, and every rule is a scan of non-test Go files, deployment
manifests, and documents that describe the current system. A record is
not read: a changelog, a release note, anything under an `.archive`
directory, and a spec whose status the tree's `spec.settled` list calls
finished, because a record may name the mechanism it retired. Nothing here
runs a service.

The `roles` rule also reads the frontend: `.ts`, `.tsx`, `.jsx`,
`.svelte`, `.js`, `.mjs` and `.cjs` files, because a page decides access
as surely as a handler does. What no person in the repository wrote is not
read: `node_modules/`, `testdata/`, a bundler's output (`dist/`, `build/`,
a `.min` or `.bundle` file, a file carrying a `@generated`, `Code
generated by` or `DO NOT EDIT` header), an archive, and whatever `git
check-ignore` calls ignored, so a file on a laptop and not in a checkout
cannot make the gate red locally and green on the runner. A test is not
read either: a `.test` or `.spec` segment before the extension, or a
`__tests__` directory, told by the path. Inside a file that is read, a
comment is prose and a string is not: the sentence explaining why a file
stopped reading a flag is not a use of it.

| Rule | Roles | What fails |
| --- | --- | --- |
| `claims` | core | an identifier `OrgID`, `Roles`, `IsSuperadmin`, `PrincipalType`, or a string `org_id`, `roles`, `is_superadmin`, `principal_type`, outside `claims_passthrough` |
| `verifier` | core, service, platform, bff | nothing imports `latere.ai/x/pkg/authkit/jwt` (a bff is exempt from this half: it forwards and verifies nothing); a second token library; a token taken apart by hand |
| `authorizer` | core | nothing imports `latere.ai/x/pkg/authz`; a hand-rolled `POST` to a path named `authorize` |
| `envelope` | all but none | a struct whose JSON tags name `action` beside `subject` or `resource`, or `allow` beside `ttl` and `reason`, outside the shared module and outside `envelope_exempt` |
| `request-path` | service, platform, bff | a string literal `/tokeninfo`, `/userinfo/permissions`, or `/orgs/` joined with `/members` |
| `delegation` | all but none | `grantor_id`, `tokens/exchange`, `RFC 8693`, `actor: true` anywhere; `act`, `agent_id`, `actor_id` as a JSON key or a struct tag where they are a token claim |
| `roles` | all but none | `is_superadmin`, `IsSuperadmin` or `isSuperadmin`, in a Go file, a document, a manifest or a frontend source, once the block sets `roles_only: true` |
| `audience` | core, service, platform | a container that runs this repository and, across its base and overlays, sets no `<PREFIX>_OIDC_AUDIENCE`, or `AUTH_AUDIENCE` or `AUTH_AUDIENCES` for a service, to a name that is not an address |
| `core-audiences` | core | a container the declared `overlays` patch whose audience, the overlay's where it patches one and the base's otherwise, is not exactly `audience` and `api.latere.ai`: the core's own name alone, a third name, a wrong count, or one name twice. A core that declares no overlay reports `SKIP`, and an address stays the `audience` rule's finding |
| `bearers` | issuer, platform, core | two variables of one container reading one secret key; a host serving `/internal/` behind a public path |
| `no-latere-value` | core | `latere.ai` or `latere.svc` in code, a manifest or a user document, outside `api_group`, the `latere.ai/x/` module namespace, a contact address and what `overlays` declares; `specs/` is the contributor's record and is not read |
| `client-audiences` | client | a product audience in `audiences` that no file presents, or that two files present |
| `documents` | all but none | `pkg/oidclogin`, `pkg/jwtauth`, `pkg/oidc/`, `identity fabric`, `delegated token` in a live `*.md` |

Each finding is a file, a line, and a sentence saying what to do. A rule
with nothing to read prints `SKIP` and why, so a repository with no
`deploy/` learns that the audience rule did not run rather than reading it
as a pass.

The rules that read string literals read what a file says and not what it
imports. An import path is a string in the grammar and a dependency in the
file, so a package whose path holds `authorize` or `roles` is neither a
hand-rolled request nor a claim read for meaning. The rules that ask what
a file imports, `verifier` and `authorizer`, read the import list itself.

Two of the rules are heuristics. A file that both decodes unpadded base64
and splits a string on `.` is taking a token apart, which neither half
alone would show. A container is this repository's when the name its
image was built under (the last path segment of the reference, without the
registry, the tag and the digest) is exactly a command the repository
builds: `origo` runs `ghcr.io/latere-ai/origo:v1` and never
`origo-stubs`, and a manifest of another workload beside this one is
reported as a `SKIP` with its reason. An `initContainers` entry is read as
well when it declares a variable of the repository's own prefix, which is
how a check that runs before the workload says it runs with the workload's
configuration. An overlay that patches a container by name and carries no
image is the container it merges into. A path a heuristic reads wrong goes
in `skip`.

A command is a directory under `cmd/`, and it is also the module root when
the root is itself a `package main`. A repository whose image was built
under neither name declares it:

```yaml
identity:
  role: service
  audience: wallfacer
  image: wallfacerd       # the module is wallfacer; the workload is wallfacerd
```

The value is that one segment: a registry, a path, a tag or a digest in it
is refused. The key belongs to `issuer`, `core`, `service` and `platform`,
the roles whose deployments the `audience` and `bearers` rules read;
anywhere else the load refuses it.

A repository behind on one rule waives that rule and keeps the others
running, which a gate waiver could not do:

```yaml
identity:
  role: core
  waive:
    authorizer:
      until: 2026-11-30
      reason: the shared authorizer package is not adopted yet
```

A waived rule still runs and reports its findings under `WAIV`, so the
count stays visible and a waiver whose rule already holds says the waiver
can go. Past its date the rule fails on its own terms and the line says
which waiver expired. A waiver naming no rule, or a rule the role does not
run, fails the load.

An open core sometimes keeps one company's own deployment in its tree,
because the tag deploys from it. `overlays` names those paths, and the
`no-latere-value` rule reads them rather than scanning them. The rule
collects every `latere.ai` and `latere.svc` address the overlay's files
set (a line's value, not its comments), and a document may name one of
those. That address is the whole of the exemption: naming the overlay's
path in a sentence admits nothing beside it, and the same address in a Go
file or in a manifest outside the overlay, an address the overlay only
mentions in a comment, and any address no declared overlay carries are all
held as before. A declared path the tree does not hold stops the run.

`authorizer` catches a repository that asks the authorizer in a shape of
its own. `envelope` catches the other half: a repository that answers in
one, or that decodes the answer into fields it wrote itself. The evidence
is the JSON tags of a struct in a non-test Go file, because a type that
marshals the envelope is what puts the shape on the wire. Tag names are
matched whole, so an `actions` list, an `allowed_hosts` set, a
`ttl_seconds` figure and a `reasons` array are not the envelope. The
module the envelope is declared in, `latere.ai/x/pkg`, reports a `SKIP`.

Two shapes carry the envelope's field names for reasons of their own: a
core's `limits` type, and the page a list action answers with, which
carries `allow` and `reason` and no `ttl` because a page is not a verdict.
A repository that holds one names it:

```yaml
identity:
  role: core
  envelope_exempt: [authorizer/limits.go]
```

`roles_only` is one way. Once a repository has set it, the gate asks git
whether the history ever carried it, and a tree that unsets it fails.

`bff` lists the paths of a repository's browser frontend, which calls the
issuer's API with the signed-in person's own token; the `request-path`
rule does not read them. `reached_by` says who presents the repository's
audience (`clients`, the default; `services`; or `self-hosted`), which is
what the family check below expects of the issuer's client registry.

Some of the shape is only visible with every repository in view, so that
part is a subcommand over a directory of checkouts:

```sh
go tool lateregate identity family -repos ../checkouts -expect docs/layers.md
```

It fails on a repository with no block, an audience two repositories
claim, an audience a repository verifies and the issuer's client registry
does not list, an audience the registry lists and nobody verifies, and a
client presenting an audience nothing accepts. It prints the layer table
the blocks derive, and `-expect` fails when the committed copy of that
table differs.

## `postgres`: the repository's role against a shared database

When one managed Postgres serves many services, every service that
connects directly claims connection slots per replica, and once more for
its migrations at boot. The fix is a transaction-mode pool per service:
the serving path reads the pooled DSN and the migrator, which holds a
session-scoped lock, keeps the direct one. A two-line convention repeated
across many repositories drifts, so this gate holds it on every push.
Every repository says what it does with the database:

```yaml
postgres:
  role: pooled                 # none | direct | pooled
  direct_env: LUX_DB_URL       # pooled only: the two names this repository reads, written out
  pool_env: LUX_DB_POOL_URL
```

A repository whose names end in `DATABASE_URL` writes neither key and the
gate reads `DATABASE_POOL_URL` and `DATABASE_URL`; one whose Secret
carries a prefix may write `prefix: APP` instead, which derives
`APP_DATABASE_POOL_URL` and `APP_DATABASE_URL`. `direct_env` and
`pool_env` are declared together, never beside `prefix`, never under any
role but `pooled`, and they name two different variables. The gate asks
whether both endpoints are read, not how a service spells them.

| Role | What is checked | What fails |
| --- | --- | --- |
| `none` | no non-test Go file imports a Postgres client | any client import; the finding names the file and the line and says to declare `direct` or `pooled` |
| `direct` | a live waiver of this gate covers the repository; the row prints its date and its reason | no waiver, or one past its date. The finding names both ways out: move to `pooled`, or write a reason and a later date |
| `pooled` | a client is imported; some file reads the pooled name; some file reads the direct name | the missing one of the three, named |
| absent | no client is imported | any client import; the finding names the file and the three roles. A tree with no client passes and the report says the decision came from the imports |

A Postgres client is the pgx tree at any version, `lib/pq`,
golang-migrate's `postgres` and `pgx` drivers, and the shared migration
runner in `latere.ai/x/pkg`. `database/sql` alone is generic and is not
one; the driver it is opened with is, and that import is the finding.

A read of a name is one of two shapes: a call to something named for the
environment (`os.Getenv`, `os.LookupEnv`, a local `getenv`, an `envOr`
helper) with the name as a string literal or as a constant the package
binds to it, or a struct tag under the `env` key. A name in a comment, a
log line or an error message is a mention and not a read. Nothing is
type-checked for this part. What the gate cannot see is which client each
name reaches: that the pooled DSN opens the pool and the direct DSN opens
the migrator is dataflow, and stays a review item.

`direct` is an exception and costs a dated reason. The role passes only
while the repository waives this gate:

```yaml
postgres:
  role: direct

waive:
  postgres:
    reason: a library, and the consumer that calls it owns the connection
    until: 2026-12-19
```

It is the same waiver every other gate takes, so the plan lists the
repository as `WAIV postgres` and the date retires the exception. Past
that date the gate runs and the role fails, naming the date and what the
waiver claimed. The gate reads the waiver itself rather than leaving it to
the plan, because `lateregate postgres` runs one gate by name and builds
no plan.

A tree with a `pooled` role and no Go file to read fails rather than
passing. `none` over such a tree passes, because the role claims nothing a
file would have to show. `contract` prints the declared role in its
in-shape line and does not report an absent block as drift; `init` writes
no block, because the role is a decision.

One check of this gate runs under every role, the absent one included.
`json-bytes` reads types rather than import strings, and reports a value a
statement cannot carry into its parameter:

```
FAIL json-bytes   2 finding(s)
  internal/store/registry.go:811: this binds a byte slice into parameter $6
  and the statement casts that parameter to jsonb; ... bind a string, or a
  pointer to string where a nil has to stay SQL NULL, and keep the byte
  slice for a bytea column
  internal/lux/event_postgres.go:46: this binds a Go struct into parameter
  $5; ... the driver picks the wire encoding from the Go type alone, and it
  holds no encoding for that type ... encode the value and bind the encoding
  as a string
```

A pooled DSN carries `default_query_exec_mode=exec`, because a
transaction pooler hands the next transaction a different backend and pgx
cannot keep a prepared statement on the server. In that mode the server
describes no parameter, so the driver picks the wire encoding from the Go
type alone and sends every parameter in the text format. Two things go
wrong there, and an endpoint that describes the statement first hides
both, which is why no test on a direct connection sees either.

A `[]byte` goes as `bytea` and arrives as a hex literal, which a json
column refuses with SQLSTATE 22P02. On a parameter something says is json,
the check names what is accepted rather than what is refused: a string
under any name, a pointer to one, `json.RawMessage`, a value with a text
or a database value of its own, a number, and an untyped nil. Everything
else is reported. A parameter is json when the statement casts it,
`$6::jsonb` or `CAST($6 AS json)`, or when the value is a json encoding: a
marshaller's result, any `MarshalJSON`, or a raw message, followed through
conversions, locals, and the module's own helpers including those whose
declared result is `any`.

A Go struct, a Go map, or a list of a repository's own named type has no
encoding at all, and the call fails in the driver with `cannot find encode
plan` before the statement is sent. That one is reported at any
parameter, because the driver's plan lookup reads the Go type and never
the column.

A `[]byte` bound to a `bytea` column is correct and is never reported,
and neither is a clock reading, an identifier type with a text method, or
a `[]string` bound to a `text[]` column. A parameter the statement casts
to something that is not json, `$3::bytea`, is never reported as a
carrier. The check type-checks the module, so a repository whose
statements do not build is an error naming what failed rather than a
pass. A tree that calls nothing statement-shaped is not type-checked at
all and the report says so.

## `enum-go` and `enum-typescript`: protocol values stay out of implementation

These gates enforce three properties for the domains a repository names:
fields retain their enum type, implementation uses named members or typed
values, and switches handle every distinct enum value. They do not guess
whether a string is a status, an ID, or an open protocol value. Naming the
domains is the repository's decision:

```yaml
enums:
  go:
    types: [internal/state.Status]
    fields:
      internal/job.Job.Status: internal/state.Status
  typescript:
    - project: frontend/tsconfig.json
      types: [src/state.ts#Status]
      fields:
        src/job.ts#Job.status: src/state.ts#Status
```

Go selectors are a package path and type name, relative to the module or
as a full import path. `.Status` names a type in the module root. Field
selectors append the struct field. A configured domain must be a defined
string or integer type with package-level typed constants. Type aliases
retain the underlying domain identity.

TypeScript selectors are relative to the tsconfig's directory and name
`file.ts#Enum` or `file.ts#Interface.field`; type aliases and classes can
also own fields. The representation is a native string or numeric `enum`.
A literal union or an `as const` object is not a configured native enum. A
required field cannot widen to `string`, `number`, another enum, or a
union with those types. Optional TypeScript fields may also hold
`undefined`; optional Go fields may use a pointer to the configured type.

With `Status` configured, Go accepts `var s Status = Running` and rejects
`var s Status = "running"`. TypeScript accepts `status ===
Status.Running` and rejects `status === "running"`. Both gates check
assignments, arguments, returns, composite values and switches. `default`
does not cover a missing member. Duplicate-valued members count as one
value. Explicit primitive casts immediately before comparisons or switches
do not hide the original enum domain.

Use a parser that validates external values and returns named members at
input boundaries. When a parser needs a direct conversion, declare the
function and why:

```yaml
enums:
  go:
    types: [internal/state.Status]
    parsers:
      internal/state.ParseStatus: validates persisted status before converting it
  typescript:
    - project: frontend/tsconfig.json
      types: [src/state.ts#Status]
      parsers:
        src/state.ts#parseStatus: validates the API response before asserting its type
```

The exception permits conversion inside that function. It does not permit
raw enum assignments or comparisons, incomplete switches, or conversion
inside a nested callback. It does not prove the parser validates its
input; boundary tests must establish that. Enum-to-primitive conversion
remains available for serialization. This is a source and type check, not
runtime validation or dataflow tracking through arbitrary primitive
variables.

```sh
go tool lateregate enum-go
go tool lateregate enum-typescript-prepare  # after cloning or changing a lockfile
go tool lateregate enum-typescript
```

The Go gate uses the module's pinned dependencies with `GOWORK=off` and
`-mod=readonly`, under the current platform and build tags. It scans
production packages, not tests. A configured type or field that does not
resolve fails. Run the gate for each build configuration whose domain code
differs.

For a TypeScript-only repository, use an installed `lateregate` binary and
invoke `enum-typescript` directly; that command does not need a consumer
`go.mod`. The no-argument bar and the reusable Go workflow still assume a
Go repository.

The TypeScript gate needs Node and the project's installed `typescript`.
Use the tsconfig that includes application source, rather than a solution
tsconfig containing only project references. The gate reads TypeScript
and TSX files, including imported domains, and a selector names a `.ts`
or `.tsx` file. Test files and declaration files are not implementation
surfaces; ambient declarations still participate in typing. Compiler and
configuration errors fail the gate.

`enum-typescript-prepare` finds each project's nearest npm or Bun lockfile
inside the repository, verifies the lockfile and `package.json` are
tracked, and runs `npm ci` or `bun install --frozen-lockfile` once per
package-manager root. Multiple competing lockfiles fail. Checking itself
never installs packages. The reusable CI workflow prepares dependencies
only for `enum-typescript`, so Go-only repositories need neither Node nor
Bun.

## `fmt-check` and `vuln`

`fmt-check` fails on any tracked Go file `gofmt` would change, using the
`gofmt` of the toolchain `-go` names. Files under a `testdata` directory,
which the build ignores and which may be invalid Go on purpose, and
tracked files deleted from the working tree are left out; when `gofmt`
itself fails, its own message is shown. `vuln` runs
govulncheck at the version pinned in this repository and fails on a
vulnerability reachable from the module's code. `vuln` needs the network
and can change verdict with no commit, which is why neither hook runs it.
A check on a laptop scans the whole module when a Go package changed,
since new code can call a vulnerable function nothing called before, and
skips the scan when none did: the advisories that move with no commit
are CI's, which scans on every push.

## `tidy`, `actionlint`, `manifests` and `rules`: what a release reads

Four checks every service carried in a workflow job of its own, each with
its own pin of the tool. They live here so the tool is pinned once and the
check runs the same on a laptop.

`tidy` runs `go mod tidy -diff` in every module git tracks, outside
`testdata/` and `vendor/`, and fails naming each module it would change.
An untidy module builds today and stops the day a requirement it leans on
implicitly moves.

`actionlint` lints every workflow git tracks directly under
`.github/workflows` with actionlint at the version this tool pins, run
through `go run`, so the Go checksum database verifies the build. It reads
`.github/actionlint.yaml` when the repository has one. Its shellcheck and
pyflakes passes are off: they run whatever shellcheck the machine has, so a
laptop and a runner would disagree.

`manifests` renders every kustomization git tracks
(`kustomization.yaml`, `kustomization.yml` or `Kustomization`, outside
`testdata/`) with kustomize at the pinned version, through `go run`, and
fails naming each that does not render: a patch whose target is gone, a
resource that moved, a base an overlay can no longer reach. A Component is
left out, since it renders only through the kustomization that includes it.
The `kind` is read as YAML, so a Component with a trailing comment, quotes
or flow style is left out like any other.

`rules` lifts the `spec` out of every `kind: PrometheusRule` document in
the YAML files git tracks, outside `testdata/`, and checks the groups with
`promtool check rules` at the version this tool pins. A rule promtool
rejects is one Prometheus refuses to load. promtool's module cannot run
through `go run`, so the gate downloads the release archive for the
machine's platform, checks it against the SHA-256 the release publishes,
pinned here, and installs it under the user's cache directory, where the
next run finds it. It never uses a promtool on `PATH`. A file that names
PrometheusRule and does not parse fails the gate rather than leaving its
rules unchecked. Darwin and Linux on arm64 and amd64 are pinned.

None of the four has a configuration key; a repository that cannot meet one
yet waives it with a reason and a date.

## `action-pins`: every third-party action is one commit

Every Latere repository pins each third-party GitHub Action to a commit, and
the commit is the same in all of them. The list lives in this binary, in
`internal/actionpins/action.yml`: one row per action, an owner and
repository, a 40-character commit and the version it is, written as a
composite action that is never run so Dependabot keeps it current. The gate
reads the list offline, so it runs the same on a laptop and on a runner.

It reads every tracked workflow directly under `.github/workflows` and every
tracked `action.yml` or `action.yaml`, outside `testdata/`, and finds each
`uses:` of a job (a reusable workflow), of a job's step, and of a composite
action's step. A reference is keyed by its owner and repository, so
`github/codeql-action/analyze` follows the `github/codeql-action` row. Local
references (`./`), `docker://` images and anything owned by `latere-ai` are
left alone. Every other reference fails, one line each as `file:line:
message`, all in one run, when:

- its action is not in the list: add it to `internal/actionpins/action.yml`
  in latere-ai/ci-gate first, then pin it here;
- its ref is not the list's commit: a tag, a branch, a short commit or
  another commit, named as what it is, with the commit the list has;
- the commit is right and the trailing comment is not exactly
  `# <version>` from the list.

The fix for everything the list covers is one command:

```sh
go tool lateregate action-pins -w
```

It rewrites each listed action's ref to the list's commit and sets the
comment to `# <version>`, line by line, so indentation, a leading `- ` and
quotes stay, and any other comment on that line is replaced. It prints each
file it changed. An action the list does not hold is left as it is and still
fails the run. GitHub's job token cannot push changes to `.github/workflows`,
so no workflow can do this for a repository; the check fails the push and
`-w` fixes the tree.

The gate has no configuration key. It takes the same dated waiver every gate
does, and nothing more.

A change to the list ships with its sweep: the release that changes it is
followed by one commit per repository that pins ci-gate, moving the gate pin
and running `action-pins -w`.

## `frontend`: the page a release ships still builds

A repository names its Bun packages in `frontend.projects`:

```yaml
frontend:
  projects: [frontend]
```

For each, the gate checks that `package.json` and `bun.lock` are both
tracked, runs `bun install --frozen-lockfile` in the package's directory,
which fails when the lockfile no longer matches `package.json`, and then
runs whichever of `typecheck`, `test`, `build` and `e2e` the package
defines, in that order. A package stops at its first failing step, every package is
checked, and the error names each one that failed. A package that defines
none of the four fails, since there would be nothing to check.

Bun and Node must both be on `PATH`. The scripts run tools such as `tsc`
and `vite` that are built for Node, and without it Bun stands in a shim
under which a type checker can check no files and say nothing. The shared
pipeline sets up both on the runner when the plan runs this gate.

A package whose tests drive Chromium is also named in `frontend.browser`:

```yaml
frontend:
  projects: [frontend]
  browser: [frontend]
```

The gate installs no browser. The plan names `chromium:frontend` in the
`needs` of the `frontend` entry (`list -json`), the shared pipeline installs
it from there before the gate runs, and a laptop already has one.

The gate is opt-in, unlike the gates that ask the tree: a repository can
hold a Bun package that only a release builds, or a tool whose tests need
a browser, and naming the packages is the decision about which ones the
bar holds. Measured against a change (a laptop, or CI with `-since`), it
runs only when a file under a named package changed, or under a directory
`frontend.reads` lists for it, since an install and a build take minutes.

## `image`: the image a release ships still builds and starts

A repository names its container images in `image.images`:

```yaml
image:
  images:
    - name: ponsd
      version_args: [version]
      version_expect: "ponsd "
      max_mib: 40
      start_args: [serve]
      env:
        PONS_PUBLIC_URL: http://127.0.0.1:8080
      port: 8080
      probe: /livez
```

For each, the gate builds the image from `dockerfile` (default
`Dockerfile`) in `context` (default `.`), with any `build_args`, under a
local tag of its own. It then checks, in order:

1. `version_args` run in the image, and what they print starts with
   `version_expect`, so the image is the build it claims to be. Both are
   required.
2. The image is no larger than `max_mib`, when one is set.
3. The image holds no shell: `/bin/sh` does not run in it. An image that
   needs one names the reason in `allow_shell`.
4. The image starts with `start_args` and `env`, a read-only root file
   system and every capability dropped, the way production runs it, and
   answers a 2xx at `probe` on `port` within `wait_seconds` (default 10).
   The container's logs are printed when it does not. An image whose start
   needs something the gate does not bring up, such as a database, names
   the reason in `skip_start` and is not started.

Each image stops at its first failing check, every image is checked, and
the error names each one that failed. The image and its container are
removed either way. The port is published on `127.0.0.1` at a port the
engine picks, so two runs on one machine do not collide.

Docker is used when it is on `PATH`, podman otherwise; neither fails the
gate. Under podman the start adds `--read-only-tmpfs=false`: podman
otherwise mounts a writable `/tmp`, `/run` and `/dev` under `--read-only`,
where Docker and a Kubernetes read-only root mount none, and an image
that writes `/tmp` would pass on podman alone. The gate is opt-in, since which image a release ships and how it
starts is the repository's decision. On a laptop it runs only when a file
inside an image's build context changed, other than a Markdown file, or
its Dockerfile did, since a build takes minutes.

## `e2e`: the suites that need real services

The `suite` gate runs `go test` with no build tags, a stripped `PATH` and no
database, so a test that needs more than that has had to run in a job of
its own, in each repository, with its own service block and its own pins.
`e2e` declares those suites in `.lateregate.yaml` (the keys are in
[`configuration.md`](configuration.md#reference)) and runs them the same way
on a laptop and on a runner.

```
lateregate e2e                 # every suite that runs on a push, in order
lateregate e2e -only store     # the one named, whatever it runs on
lateregate e2e -on tag         # the suites that run on a tag
```

Each suite is reported by name. One that fails does not stop the ones after
it, and the run fails if any did.

**Services.** A suite lists `postgres`, `minio` or both. lateregate starts
each from an image pinned by digest, with Docker or podman from `PATH`, on a
port the engine picks on `127.0.0.1`, and waits until it answers. Postgres
gets a random password, the user and database `lateregate`, and a URL with
`sslmode=disable`. MinIO gets random keys, the region `us-east-1` and the
`buckets` the entry lists. A value in `env` writes `${postgres.url}`,
`${minio.endpoint}`, `${minio.access_key}`, `${minio.secret_key}` or
`${minio.region}` to receive them. A container's name carries a random
suffix, so a container another run or another tool holds under a similar
name is never taken for one of the suite's. Every container is removed when
the suite ends, passed or failed, and when the run is interrupted, and only
by the id its start printed. A container that does not start fails the
suite with the engine's own reason. Each carries the
owner label the `containers` gate sweeps, so a run that was killed outright
leaves nothing the next run does not remove.

**Tools.** `kubectl`, `kind` and `helm` are downloaded once at a pinned
version, checked against a SHA-256 recorded in lateregate, cached beside its
other tools and put first on the suite's `PATH`. Unlike the `suite` gate, a
suite runs with the machine's full `PATH` and environment.

**A skipped test fails the suite.** A test suite runs `go test -json`, prints
a line for each test and the output of each one that failed, and fails on a
test whose action is `skip`, naming it with the message it printed. A suite
in which no test ran fails too. A command suite fails on a non-zero exit and
on any output line that begins with `--- SKIP`. A suite that expects skips
sets `allow_skip` to the reason. Both kinds stop at their `timeout`.

**On a change.** Measured against a change, on a laptop or on CI with
`-since`, a test suite follows the rule the Go gates follow: on CI it is
skipped when every changed file is inert to Go, and on a laptop when no Go
package changed. A command suite runs when a changed file is under one of its
`reads`, and otherwise follows the same rule. Each suite left out is printed
with its reason, and the gate is skipped in the plan only when every suite
that runs on a push would be. The plan entry names `docker` when a suite
starts a service and `tool:NAME` for each tool.

## `lean`: the proofs still check

A repository that keeps a Lean 4 model of its design next to the code,
with proofs about it, is gated on those proofs the day it tracks a
`lakefile.toml` or `lakefile.lean`. Each directory holding one, outside
`.lake`, is a project, and the gate runs `lake build --wfail` in it.
`--wfail` fails the build on any warning a module logs, a cached module's
included, and a proof that uses `sorry` logs one, so a project passes only
when every theorem in it is proved. A deprecated name is a warning too.

lake runs in the project's own directory, because elan picks the
toolchain from the `lean-toolchain` file of the directory it runs in. The
project's `lean-toolchain` is what decides the Lean version.

A `lake` on `PATH` is used as it is. Without one, as on a CI runner, the
gate installs elan at the version this tool pins, checked against the
SHA-256 elan's release publishes, under the user's cache directory, and
that elan fetches the project's toolchain the first time lake runs. The
next run on the machine reuses both. A Lean toolchain is a few gigabytes
unpacked, so a runner that starts empty spends about a minute on it.
Darwin and Linux on arm64 and amd64 are pinned; elsewhere, put lake on
`PATH`.

## `tla`: the models still check

A repository that keeps TLA+ models of its design next to the code is
gated on them the day it tracks one. A model is a `.cfg` file whose
directory also holds the specification it configures: `X.cfg` checks
`X.tla`, and so does `X.stale.cfg`, a second configuration of the same
specification under a label. A `.cfg` with no tracked `.tla` beside it
belongs to some other tool and is not a model, and nothing under `.lake`
is.

The gate runs TLC on each model in turn, sorted by path, in the model's
own directory, with a fresh metadirectory it removes afterwards. A model
passes when TLC exits 0. A configuration that exists to show a violation,
such as writers that check a state read earlier, which the model must still
catch leaving the table, says so with a line that is a TLA+ comment:

```
\* expect violation: Follows
```

Such a model passes only when TLC exits non-zero and reports `Error:
Invariant Follows is violated.` or `Error: Action property Follows is
violated.`. A model that TLC now passes fails the gate, because it no
longer finds the violation it exists to show. Each model prints one line,
and a failure prints the last 30 lines of TLC's output, so the
counterexample is in the log.

TLC needs a Java runtime and the gate does not download one. It uses
`$JAVA_HOME/bin/java`; then a `java` on `PATH` that runs, since macOS ships
a `/usr/bin/java` that fails until a JDK is installed; then the Homebrew
openjdk. With none, the gate fails and says so: run `brew install
openjdk`, or set `JAVA_HOME`. The jar is `tla2tools.jar` at the version
this tool pins, checked against its SHA-256 before every use and kept in
the same cache directory as the elan install, under a lock so two runs on
one machine do not write it at once. Later runs reuse it while it matches,
and fetch it again when it does not.

The models a repository renders from its transition tables with
`latere.ai/x/pkg/statemachine/statemachinetest` are of this kind: each
table gets `X.cfg`, which TLC must pass, and, where the table allows it,
`X.stale.cfg`, which TLC must fail on `Follows`.

The gate is not change-scoped: it runs whenever it applies, as `lean` does.
