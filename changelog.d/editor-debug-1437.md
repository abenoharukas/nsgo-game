### Added

- `game dev -debug`: run the game under the Delve debugger on the native target and print a ready VS Code or GoLand attach configuration when Delve announces its listen address (#1437).
- Editor: a Debug run mode (toolbar **Debug** button, `CmdDebugGame`, **Mod+Shift+D**) launches `go tool game dev -debug` and shows Delve's listen address in the status bar, with actions to copy the attach configuration or write it to the project's `.vscode/launch.json` (#1437).
- Editor: `file:line` entries naming a Go source file in the Output panel — every Go stack frame of a panic included — open in the external editor at that line (#1437).
- Templates: every project template now ships an `Attach to game` configuration in `.vscode/launch.json` and a debugging section in its README (#1437).
