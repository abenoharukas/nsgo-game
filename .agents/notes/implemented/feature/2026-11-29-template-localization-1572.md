# Agent Note: Template locale selection

Status: implemented

## Problem

Templates needed a consistent way to select localized catalogs from device language tags.

## Decision

Add `TemplateLocale` with exact-tag, base-language and deterministic first-catalog fallback.

## Alternatives considered

- Per-template language switches drifted and often ignored regional tags.
- Returning an empty locale leaves templates displaying raw keys.

## Consequences

Templates can share one locale-selection policy. Catalog population and UI migration remain follow-up work.
