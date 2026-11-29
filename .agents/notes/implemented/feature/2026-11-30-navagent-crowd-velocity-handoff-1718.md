# Agent Note: Navmesh crowd velocity handoff

Status: implemented

## Problem

3D navigation agents already exposed desired velocities and accepted externally selected velocities, but groups lacked a stable helper for crowd solvers to apply those results while preserving corridor movement.

## Decision

Add `NavAgentGroup.StepWithVelocities`, applying one velocity per group agent in stable order and falling back to each agent's desired velocity when omitted.

## Alternatives considered

- Reimplementing corridor integration in a crowd package would duplicate surface tracking and arrival behavior.
- Mutating `SetVelocity` before `Step` would be overwritten by the agent's own steering calculation.

## Consequences

ORCA-style crowd systems can compute avoidance vectors separately and hand them back without bypassing navmesh corridor logic. Full neighbor gathering and boundary extraction remain caller responsibilities.

## Verification

Focused test verifies stable velocity order moves two targeted agents through the group helper.
