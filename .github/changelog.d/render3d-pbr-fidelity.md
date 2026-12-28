### Added

- `pkg/render3d`: add pure-Go multi-scattering GGX + Charlie sheen DFG LUT generator (`GenerateDFGLUT`, `UploadDFGLUT`), analytical `DFGMultiscatterApprox`, `EnergyCompensation`, `EvaluateIBLMultiScatter` / `EvaluateIBLHDRMultiScatter`, and `MultiScatterWGSL`.
- `pkg/render3d`: add Tokuyoshi & Kaplanyan geometric specular anti-aliasing (`ComputeKernelRoughness`, `FilterRoughnessSpecularAA`, `SpecularAAWGSL`) and Karis vMF normal-map roughness mipmap prefiltering (`PrefilterRoughnessMipChain`).
- `pkg/render3d`: add physically-based camera exposure (`PhysicalCameraExposure`, `EV100`, `PhotometricExposure`, `ToneMapOptions.WithPhysicalExposure`) and photometric light unit conversions (`LumensFromWatts`, point/spot/area conversions, `PreExposeLightRig`).
- `pkg/gltf`, `pkg/render3d`: support `KHR_materials_retroreflection` parsing/validation and retroreflective specular + IBL shading.
