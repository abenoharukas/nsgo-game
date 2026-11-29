# Agent Note: Complete template guides and language-rendering caveat

Status: implemented

## Problem

Four shipped templates had no standalone guide or website sidebar entry, so their organization and test paths were hidden in the long templates overview. The RTL documentation also described visual reordering without saying that it does not shape Arabic or other joining scripts. Render3d budget tables had no device provenance.

## Decision

Split the four existing bilingual template sections into standalone guide pages and add them to the shared website docs group. Keep the overview table as the catalog and link it to the new pages. State that `VisualOrder` does not perform glyph shaping and direct Arabic-like scripts to `DrawPlatform` or a shaping-aware stack. Label the render3d budgets as starting estimates and point users to `RenderStats` and `FrameProfiler` for target-device measurement.

## Alternatives considered

- Add only links to the existing sections. Rejected because the long overview is not discoverable as a page per template and cannot provide sidebar or llms entries.
- Claim specific phones as the budget sources. Rejected because the repository has no recorded measurements for those tables.
- Add shaping code to `l10n` or `text`. Rejected because this documentation issue should describe the current boundary and renderer choices.

## Consequences

- Each of the four templates has a stable bilingual URL used by the sidebar and generated documentation index.
- Authors using Arabic or other joining scripts have an explicit limitation and renderer path.
- Teams must profile representative scenes on their own target devices before treating the default GPU budgets as release ceilings.

## Verification

Ran the repository guide-link checker and `bun run verify-notes`; the docs-only change does not alter Go packages or generated schemas.
