### Added

- `game/lights2d`: multiplied offscreen light buffer (`BufferScale`, content-hashed `OffscreenCanvas` caching, `core.CompositeMultiply`), textured cookie lights (`Light.Texture`, `TextureScale`), `BlendMode` (`BlendAdd`, `BlendSubtract`, `BlendMix`), `ShadowColor`, multi-origin soft-shadow penumbra (`ShadowSoftness`), per-light `Height` for normal maps, `ItemMask`/`ShadowMask`, `Occluder.LightMask`, `Scene.DrawMask`/`EvaluateAtMask`, and parallel `DirectionalLight{Angle, Color, Energy, MaxDistance}` (#1375).
- `game/lights2d`: GPU Kage normal-map fragment shader (`NormalMapShader`, `Scene.NormalMapPaint`, up to 32 point/spot lights and 4 directional lights per pass) used by `NormalSprite.Draw` with automatic fallback to cached CPU `ShadeNormalMap` when shaders are unavailable or `PreferCPU` is set (#1375).
- `game/scene`: `Layer.LightMask` (`SetLightMask`, `EffectiveLightMask`) and `Scene.DrawLit` partitioning lit world layers by light mask while drawing unlit (`LightMask == 0`) and screen-space layers after the light pass (#1375).
- `game/sceneformat`: `light2d.texture` image dependency tracking, layer/object/override `lightMask`, and published `Light2DComponent` / `Occluder2DComponent` definitions in `scene.v*.json` (#1375).

### Changed

- `game/lights2d`: `Scene.Draw` now defaults to `Mode: Multiply` (preserving `Mode: Overlay` for low-power devices); `Light` and `NormalSprite` are no longer comparable due to `Light.Texture` (`core.ImageSource`) and cached GPU uniform buffers (#1375).
- `game/sceneformat`: bumped `Lights2DComponentVersion` from `1` to `2` for `light2d` and `occluder2d` (keeping `version: 1` backward-compatible) and updated `BuiltScene.Draw` to render lit layers by `LightMask` before unlit layers and objects (#1375).
