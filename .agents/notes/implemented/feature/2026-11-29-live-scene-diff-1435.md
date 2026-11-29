# Agent Note: Live scene diff contract

Status: implemented

## Problem

Running games had no shared representation of added, removed or changed scene objects for hot reload.

## Decision

Add `DiffScenes` and `SceneDiff` with deterministic object-ID changes and before/after snapshots. Runtime apply and watcher layers can consume this contract without mutating scene files.

## Alternatives considered

- Rebuilding the whole scene loses runtime state and makes conflicts invisible.
- Field-specific ad-hoc callbacks would not support generic scene tooling.

## Consequences

Hot-reload bridges can report precise scene changes. Live entity apply, conflict tracking and release stubs remain follow-up work.
