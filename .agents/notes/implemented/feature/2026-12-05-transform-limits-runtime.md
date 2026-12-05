# Runtime transform limits

The scene format's object limits are applied at runtime through one shared `ClampedTransform2D` helper. This keeps 2D entity hierarchy transforms and direct affine transforms consistent with authored bounds; values outside a bound are clamped before entering the runtime transform. The helper preserves nil scale defaults of one.
