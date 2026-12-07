# Render 3D half-resolution premultiplied SSR and anisotropic GGX roughness blur screenshots

| File | Kind | Author | License |
| --- | --- | --- | --- |
| `before.png` | Deterministic software-GPU 3D render of neon storefront pillars over a wet pavement floor using full-resolution single-tap mirror `SSRPass` (`HalfRes: false`, `RoughnessBlur: 0`) | NSGo Game contributors | [Apache-2.0](../../../LICENSE) |
| `after.png` | Deterministic software-GPU 3D render of the same scene using half-resolution premultiplied `SSRPass` with bilinear upsampling and 6-tap screen-space anisotropic GGX glossy roughness filtering (`HalfRes: true`, `RoughnessBlur: 0.95`) | NSGo Game contributors | [Apache-2.0](../../../LICENSE) |

`TestGenerateSSRHalfResAnisoScreenshots` in `pkg/render3d` regenerates both PNGs with the software GPU renderer: `SCREENSHOT_OUT_DIR=../../docs/screenshots/render3d-ssr-halfres-aniso go tool nsgo test ./pkg/render3d -- -run TestGenerateSSRHalfResAnisoScreenshots`.
