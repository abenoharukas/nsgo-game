# Agent Note: Save diagnostics

Status: implemented

## Problem

Templates received inconsistent raw or silent save-load failures, and future-version saves lacked a stable user-facing reason.

## Decision

Add `save.DiagnosticError` with stable codes, slot identity, message and recoverability. Future-version saves are explicitly non-recoverable.

## Alternatives considered

- Passing raw Go errors leaks implementation details and makes localization inconsistent.
- Silently disabling saves hides data-loss risk from players.

## Consequences

Template UI can render localized diagnostics consistently. Wiring every template's startup/save flow and localized message catalogs remains follow-up work.
