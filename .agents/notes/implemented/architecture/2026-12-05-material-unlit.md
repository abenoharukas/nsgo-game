# Per-material unlit shading

Material files already exposed `unlit`, but scenemodel discarded it and always used the global lit pipeline. The runtime Material now preserves the flag, prebuilds unlit pipelines when needed, and selects that pipeline per part. This keeps mixed lit/unlit scenes working while retaining the renderer-wide shading mode for editor views.
