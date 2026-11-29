# Agent Note: Asset package cap reports

Status: implemented

## Problem

Export presets already described delivery locations and byte caps, but no tooling measured groups against those limits or produced deterministic package reports.

## Decision

Add a small platform-neutral `pkg/tooling/assets` layout function that consumes measured groups and `project.AssetDelivery`, places unmentioned groups in the main package, sorts files and package names, and returns a typed cap error with the report.

## Alternatives considered

- Implementing platform-specific NSGo subpackage writers would require upstream APIs that are not available in this repository.
- Enforcing caps from filesystem traversal order would make CI failures unstable.

## Consequences

Release tooling can enforce main and total package limits before platform publication while preserving the existing project format. Subpackage declarations and runtime loading remain with the platform adapter once upstream support lands.

## Verification

Focused layout tests cover deterministic placement, sorting, unmentioned groups, total accounting, and cap failures.
