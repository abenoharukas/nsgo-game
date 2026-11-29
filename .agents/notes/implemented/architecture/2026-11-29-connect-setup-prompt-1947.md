# Agent Note: the Connect dialog's Copy setup prompt button

Status: implemented

## Problem

PR #2042 shipped the plugin manifests, the onboarding skill and `go tool game mcp prompt`, but left the issue's last acceptance item open: the editor's Connect dialog offered only the Copy button for `go tool game mcp install`, so a person sitting in the dialog had no way to hand the agent the full reuse-install-prove setup steps without leaving the editor and running a command.

## Decision

The setup prompt's text moved from `internal/gamecli/mcp_prompt.go` onto `editor.AgentSetupPrompt(host)` in `pkg/editor` — the import direction runs `gamecli` → `editor`, so the CLI could not be imported from the dialog. The function validates the host against the same `claude`, `codex`, `other` list and returns the identical wording; `game mcp prompt` is now a thin wrapper that keeps its own usage error (exit code 2 on an unknown host) and delegates the text. The dialog's Copy setup prompt button (`connect-copy-setup-prompt`) copies `AgentSetupPrompt("")` — the host-neutral prompt — because the dialog cannot know which agent the person is pasting into; the per-host wording stays on the command. The copied state, the toast and the two-second "Copied" label reuse the install command's `connectCopied` flag, since only one button is pressed at a time. The screenshot test opens the dialog at `ConnectStepInstall` with `OpenConnectDialogAt`, asserts both buttons exist and captures the pressed state.

## Alternatives considered

- Keep the text in `gamecli` and have the editor shell out to `go tool game mcp prompt`: runs a second binary from inside the editor, and the CLI is not guaranteed to be on PATH where the editor runs.
- Add three buttons, one per host: triples the row for wording the person can get by re-running the command with `-host`, and the dialog still cannot guess the host.
- Give the editor its own copy of the prompt text: the two copies drift, which is exactly the failure a single source beside the onboarding skill avoids.

## Consequences

The prompt's wording has one home, and a change shows up in the command output, the dialog button and the onboarding skill's sibling text in one commit. `editor.AgentSetupPrompt` is now public API, so renaming it is a breaking change for importers of `pkg/editor`. The host-neutral prompt tells the agent to configure the two stdio servers by hand instead of naming a plugin command, which is correct for an unknown client but longer than what a Claude Code or Codex user gets from `mcp prompt -host`.
