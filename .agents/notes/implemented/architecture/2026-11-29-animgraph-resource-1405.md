# Agent Note: 3D animation graph resource

Status: implemented

## Problem

3D animation state machines, blend spaces, one-shots and bone masks existed only as Go-built values and could not be reviewed or edited as scene assets.

## Decision

Add a versioned `animgraph` resource with model path, typed parameter declarations, layers, state machines, blend1d samples, transitions, one-shots and bone-name masks.

## Alternatives considered

- Keeping graphs in Go closures prevents editor inspection and deterministic asset diffs.
- Reusing 2D state files would omit layers, masks and 3D clip semantics.

## Consequences

Future anim3d loaders and editors can consume one stable graph format. Runtime pose evaluation, clip/bone resolution and cycle validation remain follow-up work.
