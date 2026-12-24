# Specs

How this repository is built and why. Written for whoever changes it next;
the README is for whoever uses it.

Read [[000-bootstrap]] first for why the repository exists, then
[[001-gate-principles]] for the four decisions every gate here has to hold.

| # | Spec | Status | Scope |
|---|---|---|---|
| 000 | [Extract the shared per-push gates](000-bootstrap.md) | complete | Why this repo exists, the org survey behind it, and what shipped |
| 001 | [What makes something a gate here](001-gate-principles.md) | complete | Runs locally, config in the consumer, reasons are mandatory, nothing passes vacuously |
| 002 | [Gate this repository's own dependency graph](002-dependency-footprint.md) | complete | A `depcheck` subcommand, so the argument for this repo's existence stays true |
| 003 | [Gate the temporary directories a test run leaves behind](003-tempdir-leaks.md) | complete | A `tempdir` subcommand: run the suite against an empty TMPDIR, fail on survivors |
| 004 | [Gate the license notice every source file carries](004-license-headers.md) | complete | A `license` subcommand: every source file carries the SPDX notice the repo declared |
| 005 | [Merge the coverage tiers, and fail the packages no tier measured](005-cover-tiers-and-unmeasured-packages.md) | complete | `cover` takes repeated `-profile`, and a package no profile mentions fails |
| 006 | [Declare the gate set, and fail a repository that is missing one](006-gate-set-contract.md) | complete | A `contract` subcommand: the required gate set is compiled in, absence fails, exemptions carry a reason and a date |
| 007 | [Lint the archive, and fail a terminal spec that never moved into it](007-archive-placement.md) | complete | `spec.archive`: finished specs belong in `.archive/`, and the specs already there are parsed and held to the vocabulary |
| 008 | [The binary is the whole bar, and a repository runs it with no arguments](008-one-bar.md) | complete | `lateregate` runs every gate; recipes, pins and defaults move into the binary; waivers replace per-repo targets |
| 009 | [contract reports the ways a repository has drifted from the shared shape](009-contract-reports-drift.md) | complete | `contract` checks the wiring files, `hook` and `init` write and run them |
| 010 | [A reusable workflow that runs lateregate and nothing else](010-ci-workflow.md) | complete | `lateregate.yml` in latere-ai/ci builds its matrix from `lateregate list -json` |
| 011 | [The hooks hold every cheap gate, and pre-push lints what the push changes](011-hooks-hold-the-cheap-gates.md) | complete | `hook` adds goimports, license, and otel-client over staged files; a `prepush` runs golangci-lint on the packages a push changes; `contract` and `init` know the second hook |
| 012 | [A tag is a release, and a release has notes](012-a-tag-is-a-release.md) | complete | `release-notes` prints the `CHANGELOG.md` section for a tag or fails; `prepush` refuses a release tag without one; `release` cuts the tag; `contract` and `init` know the changelog |
| 013 | [Gate the register of the strings a user reads](013-registers-gate.md) | complete | A `registers` gate: string literals handed to the functions a repository names as user surfaces carry no import path, package-qualified identifier, Kubernetes object, or file path |
| 014 | [One instrumented run of the suite carries test, race, cover, tempdir and hermetic](014-one-suite-run.md) | complete | A `suite` gate: vet, then one `go test -race` with a cover profile under the hermetic PATH inside the watched TMPDIR; the five gates fold into it in the plan, and CI runs one job where it ran five |
| 015 | [The spec deck's cross-reference is one parser and one gate](015-spec-names-gate.md) | draft | `specdeck`, the first package this module exports, and a `spec-names` gate over the names a deck defines; the two copies of `tools/specindex` and their CI jobs go |
| 016 | [Go enum domains use named types and members](016-go-enum-domains.md) | complete | Type-aware Go enum members, domain fields and exhaustive switches |
| 017 | [TypeScript enum domains use named types and members](017-typescript-enum-domains.md) | complete | Type-aware TypeScript and Vue enum checks through the project compiler |
| 018 | [Enum gates run from the shared plan locally and in CI](018-enum-gate-wiring.md) | complete | Strict policy configuration, gate dispatch, frontend preparation and CI wiring |
| 019 | [Gate the identity shape every repository integrates](019-identity-gate.md) | partial | An `identity` gate: a role per repository in `.lateregate.yaml`, static rules per role for the family's identity shape, and a family check across repositories |
| 020 | [Green before you cut, and the refusal says who acts](020-green-before-cut.md) | complete | `release` reads CI through the GitHub API before the bar runs: a red run on the default branch, or a previous tag that deployed and published no Release, refuses with the run URL, the failing job, and a line naming BUDGET, INFRA or CODE |
| 021 | [Gate the Postgres role every repository declares](021-postgres-gate.md) | complete | A `postgres` gate: a role per repository in `.lateregate.yaml`, `none`, `direct` or `pooled`; a client import scan for the first, static reads of the pooled and direct DSN names for the last, and an undeclared consumer caught by its imports |
| 022 | [The postgres gate takes the two names, it does not derive them](022-postgres-names-are-declared.md) | complete | `postgres.direct_env` and `postgres.pool_env`: a repository writes the two environment names it reads instead of having them derived from a prefix, because the variable name is the service's surface and the Secret key is the family contract |
| 023 | [The direct role needs a dated waiver](023-direct-needs-a-dated-waiver.md) | complete | `postgres.role: direct` passes only under a live `waive: postgres` entry, so a repository on the direct endpoint is a recorded, dated exception rather than a silent default |
| 024 | [A failed rollout is history, not a veto on the next cut](024-a-failed-rollout-is-history.md) | complete | The previous tag's red Release run becomes a warning naming the run, the job and the actor; the window's push-triggered runs stay hard vetoes, and a green release run that published no GitHub Release still refuses |
| 026 | [A core names two audiences, its own name and the origin](026-a-core-names-two-audiences.md) | complete | `core-audiences`, an `identity` rule for the core role: the declared production overlay names exactly `identity.audience` and `api.latere.ai`; a hosted-plane name, a wrong count, a duplicate or a missing patch is a finding; arca and origo carry a dated waiver until 027 and 029 land |
| 025 | [A json parameter is not bytes, and the pooled endpoint is where that shows](025-json-parameters-are-not-bytes.md) | complete | `json-bytes`, a type-aware check in the `postgres` gate under every role: a byte slice bound into a parameter the statement casts to json, or carrying a json encoding, is the failure the pool reports and the direct endpoint hides; a `bytea` bind stays quiet |
| 027 | [Gate the containers a test run leaves behind](027-container-leaks.md) | complete | A `containers` property of the suite and a `reap` package for test helpers: containers labeled with their owner process and the run, swept when the owner has exited, and removed and failed on when a run leaves them; a `container-labels` gate holds every package that imports testcontainers-go to importing `reap` |
| 028 | [A client reaches the platform through the Go SDK](028-platform-via-sdk.md) | complete | A `platform-via-sdk` gate a client turns on: a string naming a platform route, folded through concatenation, the module's constants and fmt formats, and a `net/http` request or `url.URL` addressed to one or to `api.latere.ai`, fail outside the SDK's module and tests; each finding names the SDK call or says to add it; `platform_via_sdk.allow` takes a route with its reason |
| 029 | [A repository's Lean proofs build](029-lean-proofs-build.md) | complete | A `lean` gate for a repository that tracks a Lake project: `lake build --wfail` in each project's own directory, so a `sorry` fails it; a `lake` on `PATH`, or elan at a pinned version and digest installed under the cache directory, which fetches the toolchain each project names |
| 030 | [What a model or a person reads keeps to the do-not-use list](030-do-not-use-words.md) | complete | A `words` gate a repository turns on by naming what its readers read, over a do-not-use list the binary embeds and a repository may add to: each form, matched as whole words, fails in the files a model reads and their tool names, the string values a person reads, and spec titles and Overview sections; each finding names the reason and the preferred words; `words.allow` takes a word, a text or a path with its reason |
| 031 | [On a laptop the bar checks what changed since the default branch, and no lint waits for another](031-a-laptop-checks-the-change.md) | complete | `lateregate` and `check` off a runner measure the change from the merge base with `origin/HEAD` (committed, uncommitted, untracked), give each path to its nearest package, and narrow `suite` and `lint` to the changed packages and their importers with the floor on the changed ones, scan `vuln` only when a Go package changed, and skip an untouched `lean`; a dependency, `vendor/`, the bar's config, a removed package or anything unmeasurable checks the whole tree, as `-all`, CI, a release and `list` always do; no lint takes golangci-lint's machine-wide lock |
| 032 | [A laptop check holds the packages a change reaches without touching to the coverage they had at the base](032-untouched-packages-keep-their-coverage.md) | complete | The scoped floor reruns the run's tests over the base, rebuilt in place with `go test -overlay`, and compares covered blocks in each untouched package the run's tests link; one that lost a block, or whose base cannot be replayed, is measured over every test that reaches it and held to the floor; the extra runs are the suite's |
| 033 | [What a release reads is checked on every push, with the tool pinned once](033-what-a-release-reads-is-checked-on-push.md) | complete | `tidy`, `actionlint`, `manifests` and `rules` gates, each applying when git tracks its subject: `go mod tidy -diff` per module, actionlint and kustomize at pinned versions through `go run`, and promtool at a pinned release archive checked against its digest and cached, over every PrometheusRule's spec |
| 034 | [The frontend a release ships installs, typechecks, tests and builds on every push](034-the-frontend-a-release-ships-builds-on-push.md) | complete | A `frontend` gate over the Bun packages `frontend.projects` names: both files tracked, a frozen install, then whichever of `typecheck`, `test` and `build` each defines; Bun and Node from `PATH`; on a laptop only when a named package changed |
| 035 | [The image a release ships builds, proves its version, and starts read-only on every push](035-the-image-a-release-ships-starts-on-push.md) | complete | An `image` gate over the images `image.images` names: build, `version_args` output against `version_expect`, a size cap, no `/bin/sh` unless `allow_shell` gives the reason, then a read-only start with no capabilities answering its probe on an engine-picked port unless `skip_start` gives the reason; Docker or podman from `PATH`; on a laptop only when a build input changed |
| 036 | [CI checks what changed since the last green commit, and one caller fits every repository](036-ci-checks-what-changed-since-green.md) | draft | `-since green` on CI: a gate runs over the whole tree or skips; Go gates skip when every changed file is inert to Go; `frontend.reads`, `frontend.browser` and an `e2e` script; the plan carries `needs` and `os`; `init` writes one caller for every repository |
| 037 | [End-to-end suites start their own services and fail when a test skips](037-end-to-end-suites-start-their-own-services.md) | draft | `e2e` entries run tagged Go tests or a command against Postgres and MinIO that lateregate starts, with pinned kubectl, kind and helm; a skipped test fails the suite unless `allow_skip` gives the reason; `modules` runs the suite in nested modules |
| 038 | [Every third-party action is the organization's one commit](038-every-third-party-action-is-one-commit.md) | complete | An `action-pins` gate over an embedded list, one commit and version per action; findings by `file:line`, and `action-pins -w` realigns the tree; a change to the list ships with its sweep |
| 039 | [A private repository builds, releases and deploys from a workstation](039-private-repositories-ship-from-a-workstation.md) | draft | A `ship` block makes `build`, `push` and `deploy` act on the repository: the bar then the image for the cluster's platform, the image from a release tag, a deploy of the tag's own tree pinned to a digest with the live check, and the rollout identity kept in 1Password; `release` reads no CI and publishes the GitHub release |
| 040 | [Lint a spec tree that keeps its specs in subfolders](040-nested-spec-trees.md) | complete | `spec.nested`: the spec directory and the archive are read recursively, a spec is named by its path, `depends_on` resolves from the root, the spec directory or the archive, and an index row for a parent covers its children |

## Conventions

Status is one of three values, and the difference is meant to be legible
from the word alone:

- `draft`: nothing of it is in the product
- `partial`: in the product, a named criterion still open
- `complete`: in the product, every criterion holds

Frontmatter carries `title`, `status`, `depends_on`, `affects`, `effort`,
`created`, `updated`, `author` and `dispatched_task_id`. Cross-references
use `[[000-bootstrap]]` wikilinks.

`make spec-lint` checks all of it: that the frontmatter parses, that the
status comes from the vocabulary above, that `depends_on` edges resolve and
form no cycle, that every spec appears in the table with the status it
claims, and that every wikilink points at something. The rules live in
`.lateregate.yaml`.

This tree files nothing under `specs/.archive/`. Every spec here is still the
live record of a gate that runs, so none of the three statuses is terminal and
`spec.archive` is unset. A tree that retires finished specs sets it; see
[[007-archive-placement]] for what the rule then asserts.
