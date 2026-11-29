# Agent Note: Deterministic template gallery fallback

Status: implemented

## Problem

The editor and website had cover and preview fields, but the editor registry did not assign a cover and the shared website fallback asset was absent. Cards therefore relied on a color swatch or a missing image while template-specific deterministic captures were still pending.

## Decision

Ship one inline SVG cover at `website/public/gallery/templates/cover.svg` and assign its project-relative URI to every template card produced by `game editor`. Keep `ProjectTemplate.Preview` empty and preserve the website's optional hover preview behavior until a deterministic clip is accepted. Update both template guides to describe the fallback and the capture boundary.

## Alternatives considered

Generating a different image per template without approved deterministic captures would imply visual content that has not been measured. Omitting the cover until all captures exist leaves the gallery with a broken or empty media region, so a single stable fallback gives every card a valid asset.

## Consequences

The editor and website now render a valid deterministic cover for every template. Template-specific clips remain opt-in, avoiding network or media fetches for cards without an accepted capture.

## Verification

`go tool nsgo test ./internal/gamecli -- -run TestEditorOpensStartScreenWithoutArgsAndDemoActionWorks -count=1` passes, and `go tool nsgo check ./internal/gamecli` passes.
