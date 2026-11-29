# Agent Note: CI scope and aggregate required check

Status: implemented

## Problem

Every pull request started every heavy lane, including one that edits only prose in `docs/en` and `docs/zh` (#1950). Filtering a workflow by path is not an answer: a required check whose workflow never starts stays pending and blocks the merge, and without an aggregate job each lane would have to be listed in branch protection by name.

## Decision

- `internal/ciscope` classifies a pull request once, in the Check workflow's `scope` job, and writes `full`, `mobile` and `docs` to `GITHUB_OUTPUT`. It diffs `git merge-base <base> HEAD` against `HEAD` with renames split into the deleted and the added path, so moving a file out of a code tree counts as a code change.
- Classification is a table in Go. Paths under `.github/`, `.agents/skills/`, `benchmarks/`, `cmd/`, `examples/`, `internal/`, `pkg/`, `skills/`, `template/`, `tools/` and `website/` are full, Markdown included, because template READMEs and agent skills are embedded into binaries and checked by tests. `docs/`, `design/`, `changelog.d/`, `.agents/notes/` and Markdown elsewhere are documentation. Any other path is full, and so is an empty diff.
- A documentation change is promoted to full when its copy-paste contract changed against the merge base's copy of the file: a line inside a fenced `sh`, `bash`, `shell` or `console` block, or a line naming `go tool game`, `go tool nsgo`, `game new` or `go run`.
- A push, a manual run, a missing base and any git error are full. The classifier never fails the run on its own account.
- The `check` and `apple` jobs keep running, so their names always report, and skip setting up Go and every Go step when the scope is not full. The Depot runner label check always runs.
- `Required CI` runs with `if: always()`, needs `secrets`, `scope`, `check` and `apple`, and fails unless every one of them succeeded.

## Alternatives considered

- **Workflow-level `paths` filters**: they save the runner start-up too, but a skipped required workflow never reports and blocks the merge.
- **Classifying in shell or regular expressions inside each workflow**: the rules would be spread across files and untested; a Go table has table tests and a test against a real repository.
- **Per-package test selection**: it needs a dependency graph and is out of scope for #1950.

## Consequences

- A prose-only pull request finishes the Check workflow in the time it takes to classify, and `Required CI` is the one Check workflow status to require.
- This first slice scopes only the Check workflow. `test.yml`, `quality.yml` and `examples.yml` still run in full on every pull request; scoping them needs a light lane that still runs `internal/repocheck` and the docs parity checks, and a way for `Required CI` to cover lanes in other workflows, which `needs:` cannot reach.
- Adding a code tree at the repository root needs no change: unknown paths are full. Adding a documentation tree that should be light needs an entry in `lightPrefixes`.

## Second slice: every workflow scoped (#1950)

### Problem

The Test, Quality and Examples workflows still ran in full on every pull request, including one that only edits prose, and no aggregate check covered their lanes.

### Decision

- The three workflows each grow the same `scope` job as Check (the same `internal/ciscope` run), so the classification is computed three more times but ruled by one table in Go. Duplicating the job is cheaper than a cross-workflow output plumbing, and each workflow stays self-contained.
- Every job keeps its name and gains `needs: scope`; every step except the checkout handling and the toolchain setup is guarded with `if: needs.scope.outputs.full == 'true'`, so a job always reports and never disappears from the check list. Toolchain setup stays unguarded because the Test workflow's light lane needs Go, and a cached toolchain download costs seconds.
- The Test workflow's light lane runs `go tool nsgo test ./internal/repocheck` (the README, catalogs, formats, skills and docs-parity checks) and `git diff --check` against the base commit — fetched on demand, because the checkout is shallow — on Linux when the change is not full. The changelog and notes checks stay in their own workflows, which run unconditionally.
- Each workflow ends in its own required aggregate job (`Required CI`, `Test Required CI`, `Quality Required CI`, `Examples Required CI`), each with `if: always()`, that walks its `needs` with `jq` and fails unless every lane succeeded — a skip is a failure, because only the classifier decides what skips. Branch protection lists the four names.

### Alternatives considered

- **Merging the three workflows into check.yml** so one `needs:` reaches every lane: one workflow of a thousand lines loses the per-topic concurrency groups, review history and failure isolation, and deleting shared workflow files touches everything at once; four names in branch protection is the smaller cost, set once.
- **One required job polling the other workflows' runs through the API**: it needs a token with read access and races a run that has not finished; `if: always()` plus per-workflow aggregates is stateless.

### Consequences

- A prose-only pull request runs four classifiers, the repocheck suite once, and nothing else; every check name still reports.
- A lane skipped by the classifier still counts as a failure in its workflow's required job if the classifier allowed it wrongly — the classifier is the only gate.
- The `mobile` output of the classifier remains reserved: no job reads it yet, and a size-budget job that should also run on mobile-only changes can read `needs.scope.outputs.mobile` later.
