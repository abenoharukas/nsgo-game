# Agent Note: cutscene IK chains

Status: implemented

## Problem

Cutscene IK tracks could pose only two bones. Longer scene-object chains such as tails, spines and tentacles could not use the existing FABRIK and CCD solvers, and tooling did not index their object references.

## Decision

The `ik` track accepts a mutually exclusive `chain` list of at least three direct-child scene object IDs. `solver` selects FABRIK or CCD, with bounded `iterations` and non-negative `tolerance`. Playback solves in the root-parent space, converts solved points to local rotations through the shared `anim3d.SolveChainRotations` helper, preserves the tip rotation, applies optional pole projection and restores unsolved joint rotations before every frame. The parser, timeline player, asset checker, schema, docs and reference scanner validate and describe the same contract.

## Alternatives considered

Keeping multiple two-bone tracks would avoid a new format but makes shared joints fight and cannot converge as one chain. Calling the rig modifier directly would reuse more code but scene-object cutscenes do not own a glTF `Rig` pose.

## Consequences

Long scene-object chains can reach moving targets deterministically under `Seek` and stepped playback, while existing two-bone tracks keep their pole requirement and behavior. The chain runtime allocates temporary slices per solve and does not yet support per-joint angle limits.
