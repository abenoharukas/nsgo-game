# Agent Note: Locale-aware formatting helpers

Status: implemented

## Problem

Localization substituted numbers with Go defaults, producing ungrouped digits and incorrect decimal conventions for many languages.

## Decision

Add locale-aware formatting helpers for grouped numbers, percentages, durations and common language self-names. Existing string substitution behavior remains unchanged.

## Alternatives considered

- Hand-written formatting tables would be incomplete and diverge from locale conventions.
- Changing plain placeholder formatting would break existing translation output.

## Consequences

UI and localization code can opt into localized display values. Full CLDR placeholder parsing and broad language coverage remain follow-up work.
