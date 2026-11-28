# Agent Note: NavAgent ORCA handoff

Status: implemented

## Problem

Nav agents already computed a desired velocity and ORCA already solved local avoidance, but the integration contract was easy to miss. Feeding an adjusted velocity through ordinary `SetVelocity` caused the next step to steer away from it and could leave the navmesh surface.

## Decision

The 3D `NavAgent` exposes `DesiredVelocity` and `StepWithVelocity`. Callers run ORCA between those methods, then let `StepWithVelocity` perform acceleration, corridor repair, link traversal and surface tracking. The split is fixed-step and deterministic.

## Alternatives considered

Replacing the agent's internal steering from outside would duplicate corridor and surface logic. Moving ORCA into every agent would couple navigation to one avoidance policy and prevent caller-controlled priorities.

## Consequences

Crowd controllers can compose ORCA with navmesh movement without agents leaving the mesh. Full 2D/3D crowd ownership, boundary extraction and large-scale benchmarks remain follow-up work.

## Verification

Existing navagent tests cover desired velocity, external velocity stepping and corridor behavior. Targeted tests and `go tool nsgo check` pass for `pkg/pathfind3d`.
