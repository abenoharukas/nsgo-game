# Agent Note: Camera render region projection

Status: implemented

## Problem

Camera projections previously described only a symmetric full-frame frustum. A renderer that targets a crop or tile could not map the crop back to the same normalized device coordinates as the full frame.

## Decision

`scene3d.Projection` carries a normalized `ProjectionRegion`. `Projection.Matrix` remaps the selected rectangle into the target viewport while `FullMatrix` preserves the original projection for frame-wide decisions. The zero region remains the full frame. Camera helpers expose both full and region-aware projection-view matrices. Region validation is explicit and interpolation treats the zero value as the full frame.

## Alternatives considered

Changing the camera field of view was considered, but it cannot represent off-center rectangles and changes projection-dependent LOD decisions. Cropping a completed full-frame image was considered, but it does not reduce render cost and cannot provide a projection to a renderer.

## Consequences

Callers can render a normalized crop with the same perspective or orthographic camera and can retain the full projection for LOD and shadow calculations. Render-target allocation and frame-dependent renderer plumbing remain follow-up work in scenemodel.
