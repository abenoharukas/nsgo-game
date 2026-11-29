# Agent Note: Optional project startup fullscreen policy

Status: implemented

## Problem

Steam Deck builds commonly target a 1280×800 fullscreen window, but `game.yaml` had no project-level field for expressing that startup policy. Games had to duplicate the choice in platform-specific startup code, while projects that prefer a platform or player-selected window mode had no way to leave the choice explicit.

## Decision

`project.Window` stores an optional `Fullscreen` boolean under `window.fullscreen`. An omitted field preserves the platform's existing default. `File.Fullscreen()` is nil-safe and reports whether the project requests fullscreen, so startup code can pass the policy to the platform window without coupling `pkg/project` to desktop APIs. `File.Clone()` deep-copies the pointer, and parsing, encoding and cloning tests cover the field and its false default.

## Alternatives considered

Making the field a plain boolean would make omitted configuration indistinguishable from an explicit windowed request and would overwrite platform defaults. Applying fullscreen directly inside `pkg/project` would couple configuration loading to a particular desktop runtime and make headless or non-desktop targets harder to configure. Both were rejected in favor of an optional policy and a runtime helper.

## Consequences

Projects can express a Steam Deck-friendly fullscreen startup request in the shared YAML format, while callers that omit it retain platform behavior. Platform startup code still owns the actual window API call, and player settings can override the project request after launch. The helper reports `false` for nil receivers and omitted fields.

## Verification

`go tool nsgo test ./pkg/project`, `git diff --check`, `go run ./tools/changelog check`, and `bun run verify-notes` cover the configuration round trip and repository metadata.
