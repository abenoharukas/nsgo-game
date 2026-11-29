# Agent Note: Compile input guide examples and check pending issue links

Status: implemented

## Problem

The getting-started and migration guides described keyboard and controller bindings as future work after nsgo-dev/game#3 had closed. Ordinary Markdown checks could neither compile a replacement example nor determine whether an issue linked as pending had since closed. Running a new project build from inside `internal/repocheck` would make the documentation test slow and dependent on nested module resolution, while unauthenticated GitHub requests would make CI dependent on a small shared rate limit.

## Decision

`internal/repocheck/getting_started_test.go` compiles `bindGettingStartedActions` as an ordinary Go test function and requires the Go fence in each getting-started page to match that function's source exactly. The example therefore uses the real `Actions.Bind`, `Key`, `KeyCode`, `GamepadButton` and `TouchRegion` types without starting a nested build. Both languages share the same code block.

`internal/repocheck/issue_links_test.go` scans prose outside fenced code blocks for the documented pending phrases and GitHub issue links. Its network-enabled test covers the eight getting-started and migration pages changed by #1671. The main CI test step opts in with `GAME_CHECK_ISSUE_LINKS=1` and a read-only `GITHUB_TOKEN`; when one of those pages contains a pending link, one GraphQL request per repository retrieves all referenced issue states. Ordinary local test runs retain the offline scanner and HTTP unit tests but skip live state queries.

The live check is deliberately scoped to the input guides rather than every document. A repository-wide trial found pre-existing stale pending links in the accessibility and assets guides (#1777, nsgo#1049 and nsgo#1127); changing those guides belongs to separate issues. The scanner remains generic so its coverage can expand after those pages are corrected.

## Alternatives considered

- **Generate a temporary module and build the Markdown fence**: this tests the exact bytes in isolation, but duplicates module setup inside every repository test run and needs network or cache coordination for the `nsgo` tool. Compiling the identical function in the test package gives the same API checking with no nested build.
- **Use unauthenticated REST requests in every test run**: this is simple and works without a token, but one request per issue and GitHub's anonymous rate limit would add avoidable latency and flakiness. Batched authenticated GraphQL runs only in CI; local unit tests use `httptest`.
- **Check every documentation page immediately**: broader coverage is desirable, but it fails on unrelated stale links and forces #1671 to modify pages outside its requested scope. The live gate starts with the eight affected guides.

## Consequences

Changing the getting-started code fence now requires changing its compiled counterpart, and changing the compiled example without updating either translation fails `TestGettingStartedInputExample`. This is intentional duplication with an exact equality check, not a second implementation to maintain independently.

The CI test job needs `issues: read` and outbound access to `api.github.com`; API failures fail the job rather than silently accepting stale documentation. Other documents do not yet receive live issue-state enforcement, although the pending-phrase scanner and GraphQL client are reusable when their existing links are brought up to date.

Verification covers a failing-then-passing getting-started example, positive and negative pending-phrase scans, exclusion of fenced code, closed-versus-open problem reporting, GraphQL request and response handling, and a live GitHub query during the repository-wide trial.
