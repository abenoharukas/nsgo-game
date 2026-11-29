# Agent Note: Input glyph-set format

Status: implemented

## Problem

Button prompts had fixed built-in labels and icon keys, but no reviewable format for platform-specific glyph metadata.

## Decision

`GlyphSet` defines strict version-1 YAML mapping device families and input tokens to `Prompt` labels, glyphs, and icons. Unknown fields, missing version, trailing documents, and empty entries are refused. Errors are `*loaderr.Error` values with the field path and line, as the other YAML formats report them, and the format runs `formattest.Run` with an `input#glyphs` entry on the File Formats page, so its example and fixture must round-trip byte for byte. Runtime `PromptTable` remains the override and fallback mechanism, with `SetGlyphSet` and binding-aware `PromptFor` resolving current action bindings before fallback prompts.

## Alternatives considered

Keeping every glyph in Go requires code changes for art metadata. Permissive maps allow misspelled keys to silently produce blank prompts.

## Consequences

Projects can version and review prompt glyph metadata independently from code. Screen prompt nodes and shipped placeholder art remain follow-up integrations.
