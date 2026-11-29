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
