# Agent Note: Camera depth of field resolution

Status: implemented

## Problem

Scene camera DOF settings had no runtime resolver, so render integrations could not consistently turn focus and blur values into the existing post-processing configuration.

## Decision

Scenemodel exposes `Camera.DepthOfField` and `Built.ActiveDepthOfField`. A zero maximum blur disables the effect, omitted focus values use the post-process defaults, and a caller-provided pixel scale adapts blur radius for supersampled output.

## Alternatives considered

Embedding the pass in every renderer entry point was deferred because callers may render to custom targets. A resolver keeps camera semantics in scenemodel and lets render integrations schedule the existing `DepthOfFieldPass`.

## Consequences

Render paths can resolve DOF without duplicating scene-format defaulting or camera projection setup. The resolver does not itself allocate or schedule a post pass.
