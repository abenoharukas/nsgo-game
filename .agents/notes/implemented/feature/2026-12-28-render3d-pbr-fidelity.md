# Agent Note: PBR multi-scattering DFG, geometric specular AA, photometry, and retroreflection

Status: implemented

## Problem

`pkg/render3d` implemented single-scattering GGX PBR and Karis (2014) analytical split-sum IBL (`EnvBRDFApprox`), leaving four well-defined physical fidelity gaps compared to reference PBR renderers such as Google Filament:

1. Rough conductors and dielectrics lost energy because single-scattering GGX discards multiple microfacet bounces, and there was no precomputed multi-scattering DFG LUT.
2. Smooth curved geometry and detailed normal maps had no screen-space normal-derivative roughness filtering (geometric specular anti-aliasing) or load-time normal-map roughness prefiltering.
3. Exposure and light intensities lacked a physically-based camera exposure triangle (`Aperture`, `ShutterSpeed`, `Sensitivity` -> `EV100` -> saturation-based photometric exposure) and photometric unit conversions (lux, lumens, candela, nits, watts, and CPU light-rig pre-exposure).
4. `KHR_materials_retroreflection` was neither parsed by `pkg/gltf` nor evaluated in `pkg/render3d` direct lighting or IBL.

## Decision

We implement all four capabilities in pure Go with matching CPU references and WGSL helpers while preserving zero-value backward compatibility for existing scenes, golden images, and the 224-byte `PBRDrawUniform` layout:

- **Multi-scattering DFG LUT & energy compensation** (`pkg/render3d/dfg_lut.go`): `GenerateDFGLUT` deterministically integrates Filament's height-correlated Smith-GGX `DFV_Multiscatter` `(R, G)` and optional Charlie sheen directional albedo `(B)` via Hammersley sampling, with bilinear CPU sampling (`DFGLUT.Sample`), IEEE 754 float16 packing (`PixelsRGBA16Float`), and GPU upload (`UploadDFGLUT` -> `GPUDFGLUT`). `EnergyCompensation(f0, dfgY) = 1 + f0 * (1 / max(dfgY, 1e-4) - 1)` and `SpecularDFGMultiScatter` satisfy the white furnace test identically. A zero-texture analytical fallback (`DFGMultiscatterApprox` / `dfg_multiscatter_approx` in `MultiScatterWGSL`) preserves texture-slot budgets on WebGPU's 16-texture limit, and `EvaluateIBLMultiScatter` / `EvaluateIBLHDRMultiScatter` keep `EvaluateIBL` unchanged.
- **Geometric & normal-map specular AA** (`pkg/render3d/specular_aa.go`): `ComputeKernelRoughness` and `FilterRoughnessSpecularAA` (plus `SpecularAAWGSL` using `dpdx`/`dpdy`) implement Tokuyoshi & Kaplanyan (2019) roughness widening with Filament's defaults (`Variance = 0.15`, `Threshold = 0.2`) and `DerivativesScale` for dynamic resolution. `PrefilterRoughnessMipChain` implements Karis (2018)'s vMF normal-map variance mipmap prefilter.
- **Physical camera exposure & photometric light units** (`pkg/render3d/photometry.go`): `PhysicalCameraExposure` computes `EV100`, saturation-based photometric exposure (`1 / (1.2 * 2^EV100)`), and reflected/incident meter luminance/illuminance (`K = 12.5`, `C = 250`), with `ToneMapOptions.WithPhysicalExposure`. Conversion helpers cover `LumensFromWatts` (`683 lm/W`), point/spot candela↔lumen (focused reflector and unfocused bare-bulb modes), area-light lumen↔nit, and `PreExposeLightRig` to keep physically-scaled rigs (e.g., 100,000 lux sun) within float16 HDR limits.
- **`KHR_materials_retroreflection`** (`pkg/gltf/material.go`, `pkg/gltf/material_ext.go`, `pkg/gltf/gltf.go`, `pkg/render3d/light.go`): `pkg/gltf` parses, validates, and accepts `KHR_materials_retroreflection` (including `extensionsRequired` and `KHR_texture_transform`). `PBRMaterial` adds `Retroreflection` and `EnergyCompensation`, both encoded into `PBRDrawUniform.PBRParams.Z` (`retro`, offset by `+2` when `EnergyCompensation` is enabled) without widening `PBRDrawUniform` or colliding with `visibility.y` decal-owner bits `23..30`. Direct lighting blends the specular lobe toward the reflected-view half-vector `normalize(reflect(-v, n) + l)`, and multi-scatter IBL blends the specular lookup toward `v`.

## Alternatives considered

- **Replacing `EvaluatePBR` and `EvaluateIBL` defaults directly with multi-scattering**: Rejected because changing default single-scattering output would shift existing golden test renders and break backward compatibility for games tuned to legacy intensity curves. Opt-in `PBRMaterial.EnergyCompensation` and dedicated `EvaluateIBLMultiScatter` / `MultiScatterWGSL` helpers keep existing renders deterministic.
- **Packing `EnergyCompensation` into bit 23 of `PBRDrawUniform.visibility.y`**: Rejected because `pkg/render3d/render_state.go` reserves bits `23..30` of `visibility.y` for `scenemodel`'s decal owner tag. Packing `Retroreflection` + `EnergyCompensation` into the unused `PBRParams.Z` lane keeps `PBRDrawUniformSize` at 224 bytes with zero bit conflicts.
- **Shipping a pre-baked binary DFG LUT blob in the repository**: Rejected to keep the root Go module zip within `TestRootModuleZipFitsBudget` and honor the plain-text/no-redundant-binary principle; generating a 128×128 LUT on demand in pure Go takes tens of milliseconds across available CPU cores.

## Consequences

- **Benefits**: Callers gain Filament-parity PBR energy preservation, specular anti-aliasing (runtime and mipmap prefiltering), standardized photographic exposure and photometric lighting, and `KHR_materials_retroreflection` support across `pkg/gltf` and `pkg/render3d` with CPU/WGSL parity.
- **Costs**: `scenemodel.Renderer` default shaders do not yet automatically bind a `GPUDFGLUT` or sample `retroreflectionTexture` per pixel; wiring those into scene-level material pipelines remains a follow-up step once scene YAML schemas add the corresponding fields.
