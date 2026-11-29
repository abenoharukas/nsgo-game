# Agent Note: Game CLI extension lookup

Status: implemented

## Problem

The game CLI rejected every command outside its built-in list. A plugin or project tool therefore needed a separate executable name, and `game help` and shell completion could not describe it.

## Decision

`internal/gamecli` discovers tools declared in the current module's `go.mod` through `go mod edit -json`. The final path component must be `game-<name>`, with an optional `.exe` suffix or major-version suffix. If no module tool supplies a name, an executable named `game-<name>` is discovered on `PATH`. Built-in commands are resolved first. Module tools run as `go tool <path>`, while PATH tools run directly. Child processes inherit standard streams, receive `GAME_EXTENSION=1`, `GAME_VERSION` when available and `GAME_PROJECT` when a containing `game.yaml` exists. Exit statuses pass through, and help and generated shell completion include discovered names.

Plugin manifest entries and `game plugin add` integration remain follow-ups because their dependency issues are not implemented here.

## Alternatives considered

- Requiring a separate fixed binary name for every plugin keeps the built-in CLI simple, but it prevents `game <name>` and leaves help and completion unaware of project tools.
- Resolving arbitrary `go.mod` tools would make unrelated tools appear as game commands, so the `game-` prefix is required.
- Letting PATH tools override module tools makes a developer's environment silently select a different version, so module tools take precedence.

## Consequences

Projects can add a command without changing the game layer, and users see it through the same help and completion entry points. A project with a malformed or unavailable Go tool still gets the subprocess error when it invokes that extension. Plugin publishing and manifest metadata still need separate wiring before a published plugin can install its command automatically.
