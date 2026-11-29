# Agent Note: Account client sessions

Status: implemented

## Problem

This historical implementation note was missing the standard decision-record sections.

## Decision

The liveops account client stores the long-lived session through a caller-provided secure store, refreshes audience tokens with a single-flight lock, and exposes account registration, linking, profile and sign-out operations. `NewAccountForScope` binds it to NSGo's keychain API.

## Alternatives considered

None were recorded for this historical note.

## Consequences

The implementation record now follows the repository's required format while preserving its original substance.
