### Added

- `pkg/input`: `GlyphSet` is a strict version 1 YAML glyph-set file mapping device families and input tokens to prompt labels, icon keys and glyphs; `input.ParseGlyphSet` refuses unknown fields, trailing documents and empty entries, and `input.EncodeGlyphSet` writes it deterministically. `PromptFor` can resolve prompts from the player's current bindings before table fallbacks (#1724).
