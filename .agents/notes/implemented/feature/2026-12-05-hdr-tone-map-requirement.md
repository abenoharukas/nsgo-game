# Agent Note: HDR tone-map requirement detection

Status: implemented

## Problem

Scene environments can resolve color adjustments and LUT images, but callers need a single deterministic check before choosing an HDR render target and ToneMapPass resolve.

## Decision

`scenemodel.Environment.RequiresToneMapPass` reports whether resolved color adjustments or a LUT are present. It is a pure check and does not alter the existing in-shader path.

## Alternatives considered

Inspecting the source document at each render call was rejected because the resolved environment already owns decoded LUT state. Always forcing an HDR pass was rejected because scenes without grading retain the byte-stable existing path.

## Consequences

Render loops can opt into an HDR resolve only when grading data requires it. The actual target allocation and resolve remain follow-up work.
