# Agent Note: Run the game under Delve from the CLI and the editor (#1437)

Status: implemented

## Problem

A game made with this layer is ordinary Go code, but there was no supported path from "the game is running" to "my IDE's debugger is attached": `game dev` had no debug flag, the editor had no debug run mode, and nothing translated Delve's listen announcement into an IDE attach configuration. Users had to discover `nsgo dev -target native -debug` themselves, pick apart the output for the port, and hand-write a `dlv-dap` attach entry in `.vscode/launch.json`.

## Decision

`game dev -debug` forwards `-debug` to `nsgo dev` on the native target only (any other effective target — flag, passthrough, or `nsgo.yaml` — is refused with a usage error before anything starts). While the child runs, a line-watching writer on its stderr passes every byte through and, whenever a complete line is Delve's `API server listening at:` announcement, prints the address with the ready attach configuration. The editor gains a matching Debug run mode (`RunGameOptions.Debug`, `CmdDebugGame`, toolbar **Debug** button, **Mod+Shift+D**) that records the announced address on the active run (`Editor.GameDebugAddress`), surfaces it in the status bar with **Copy** (`CopyDebugAttachConfig`) and **VS Code** (`WriteVSCodeDebugConfig`, upserting the `Attach to game` entry in the project's `.vscode/launch.json` only on explicit request) actions, and re-announces the address in the Output panel on every rebuild. Output entries and panic-card frames that name a `.go` file open in the external editor at that line (`OpenGoFileAtLine`). Every project template ships the same `Attach to game` configuration with the placeholder port 40000 and a README section explaining the flow.

## Package topology and invariants

- **`pkg/tooling/godebug` is the single home of the wire contract.** Parsing Delve's listen line (`ParseListenAddress`), building the attach configuration (`AttachConfig`, `AttachConfigJSON`) and upserting `.vscode/launch.json` (`UpsertVSCodeLaunchConfig`) live here because both `internal/gamecli` and `pkg/editor` need them and `internal/` cannot be imported from `pkg/`. The JSON the CLI prints, the editor copies, the editor writes, and the templates ship are all the same shape from this one source; `internal/gamecli.TestTemplateDebugConfigs` pins the template copies to `godebug.AttachConfig("127.0.0.1", 40000)`.
- **The port belongs to nsgo, not to us.** `nsgo dev -debug` asks Delve to listen on `127.0.0.1:0`, so the port is a random free one per run and must be parsed from the announcement — never assumed, and never the template's 40000. The address stays the same across nsgo dev's rebuilds, and Delve reprints the line on every build, so the watcher scans continuously and each re-announcement is surfaced again: the IDE must reconnect to the new debuggee at the same address.
- **The editor never parses flags it owns.** `RunGameWith` appends `-debug` itself; the listen address travels from child stderr through `newOutputStreamWriter` into `noteDebugListenLine` on the `gameRun` guarded by `gameRunState.mu`, so `GameDebugAddress` is empty for non-debug runs and after `StopGame`.
- **`.go` navigation does not enforce project containment.** Panic frames legitimately point into the module cache and GOROOT, so `OpenGoFileAtLine` resolves relative paths against the project and passes absolute ones through unchanged, using `OnOpenSourceFile` / `OnOpenFileAtLine` when set and the OS handler (`openExternalSourceFileOS`) otherwise.
- **`.vscode/launch.json` is written only on user request.** A debug run never touches the project's files by itself; `WriteVSCodeDebugConfig` is an explicit status-bar action, and it preserves other configurations and top-level members. A launch.json with comments or trailing commas (which VS Code permits) is reported as a parse error rather than silently rewritten.

## Alternatives considered

### Hardcoding the attach port in the template and telling users to keep it

Strongest argument: a fixed port makes `.vscode/launch.json` work with zero parsing and lets the IDE attach before Delve even prints anything.

Rejected because a fixed port breaks the moment two games debug at once or the port is taken, and nsgo already chooses `127.0.0.1:0` precisely to avoid that. Parsing the announcement is a few lines and matches what the user sees in the terminal.

### Embedding the debug flow in the editor's MCP/agent tooling instead of first-class UI

Strongest argument: the agent could read the output and fill in the configuration without new editor surface.

Rejected because attaching a debugger is a human-in-the-IDE action done many times per session; it must be one shortcut and one click, and the status bar affordance is also what tells the user the address survived a rebuild.

### Having `game dev -debug` rewrite `.vscode/launch.json` itself

Strongest argument: the CLI knows the port first, so it could keep the file always correct without a button.

Rejected because a dev-server process must not silently edit project files — source control would show churn the user never asked for, and JSONC files with comments could not be rewritten safely. The CLI prints; the file changes only when the user clicks **VS Code** in the editor or copies the printed block.

## Consequences

- Users get a one-step path from `game dev -debug` or the editor's **Debug** button to an attached IDE, and every panic frame in Output becomes a one-click jump to the crashing Go line, including frames in dependencies.
- Cost: `godebug` is a new shipped package whose listen-line parsing depends on Delve's current announcement format; if Delve rewords it, `ParseListenAddress` returns `!ok` and the feature degrades to "read the port yourself" rather than breaking the run.
- Cost: VS Code launch.json files written with comments cannot be updated automatically; the user edits by hand with the copied configuration.
- `docs/en` and `docs/zh` (`cli.md`, `cli-reference.md`, `editor.md`, `from-godot.md`), all sixteen templates (plus their `internal/gamecli/_templates` mirrors) and the changelog record the flow, so the contract is discoverable from a fresh project.
