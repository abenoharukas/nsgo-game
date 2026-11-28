# Agent Note: render3d pipeline cache attachment

Status: implemented

## Problem

Renderers created a fresh GPU device without attaching NSGo's persistent pipeline cache, so shader artifacts were compiled on every launch.

## Decision

Expose `render3d.AttachPipelineCache`, which stores native artifacts in `<Scope.CacheDir>/pipelines` and uses an in-memory cache on targets with no cache directory. `scenemodel.NewRenderer` attaches it automatically, exposes cache stats, and accepts `RendererOptions.PrecompileUnlit` to compile the unlit variant during loading.

## Consequences

Applications can persist pipeline artifacts across launches, inspect cache hits and compilations, and opt into unlit warm-up before the first frame. Custom-material and other pipeline families remain caller-controlled because their descriptors depend on game-owned resources.

## Alternatives considered

Attaching a package-global cache was rejected because games can host multiple app scopes and tests need isolated cache directories. The helper keeps ownership explicit at device setup.
