# Agent Note: Grapheme-safe rich text and RTL ordering

Status: implemented

## Problem

Rich text indexed one rune per revealable unit and laid out every line in
logical order. Combining marks and ZWJ emoji could be revealed or animated
separately, while Arabic and Hebrew lines were positioned in the wrong visual
order after wrapping.

## Decision

Rich layout assigns one stable index to each Unicode extended grapheme cluster
using `github.com/clipperhouse/uax29/v2/graphemes`. The typewriter uses those
indices, so one reveal step keeps a user-perceived character intact. Each
wrapped rich line is reordered after wrapping with `pkg/l10n`'s bidi ordering,
using an explicit `RichOptions.Direction` or first-strong-character detection
for `DirectionAuto`. Platform runs continue to be measured and drawn through
`core.Drawing.FillText`, preserving the platform shaper's contextual forms.

Bitmap fonts use the same cluster indices and visual ordering. Bitmap glyph
availability and contextual Arabic joining remain dependent on the baked font,
so font baking and shaping upgrades stay separate follow-up work.

## Alternatives considered

- Reordering the source string before wrapping was rejected because it changes
  paragraph and line boundaries for multi-line RTL text.
- Making every `RichToken` store a cluster string was rejected because it would
  break callers that construct tokens with the existing `Rune` field. Stable
  shared indices preserve that API while keeping effects cluster-safe.

## Consequences

Rich typewriter reveals and per-glyph effects now operate on grapheme clusters,
and wrapped mixed-direction lines are visually ordered after line breaking.
The implementation adds the maintained UAX #29 dependency already present in
the module graph. Bitmap rendering still draws individual available glyphs,
so contextual shaping and presentation-form font baking require later work.
