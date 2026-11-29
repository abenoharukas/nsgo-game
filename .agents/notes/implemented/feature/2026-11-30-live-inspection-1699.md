# Agent Note: Live inspection admin contract

Status: implemented

## Problem

Operators lacked a shared authenticated HTTP contract for inspecting live matches, rooms, peers, and runtime health without exposing profiling on player-facing listeners.

## Decision

Add `pkg/online/inspect` with provider-neutral JSON snapshot types, an authorization middleware hook, runtime memory/goroutine stats, and opt-in net/http/pprof routes.

## Alternatives considered

- Mounting pprof unconditionally would expose sensitive runtime diagnostics on any listener.
- Coupling the package to a specific server or room implementation would prevent reuse across backends.

## Consequences

Server integrations can mount read-only admin views with their own auth and data providers. Match state dumps and mailbox-specific inspection remain provider responsibilities.

## Verification

Focused HTTP tests cover authorization and pprof absence by default.
