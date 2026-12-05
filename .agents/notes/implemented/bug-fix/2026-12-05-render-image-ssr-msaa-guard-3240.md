# RenderImage SSR/MSAA guard

`render3d.SSRPass` consumes single-sampled color and depth textures. The headless `scenemodel.RenderImage` path currently owns the render target and does not resolve MSAA before post-processing. It therefore rejects `environment.ssr` with `MSAA > 1` instead of returning an apparently valid frame with SSR silently skipped. A future integration can remove this guard once it supplies a resolve and post pass.
