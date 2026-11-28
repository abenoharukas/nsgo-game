# Agent Note: Unity migration guide package map

Status: implemented

## Problem

The Unity migration guide named outdated input and persistence APIs and did not show where common Unity packages, editor workflows, or test workflows fit in NSGo. Readers could mistake a package with a different name for an unsupported feature.

## Decision

The English and Chinese guides keep the same package map and link each Unity workflow to the current NSGo package documentation. Touch controls point to YAML `TouchControls` layouts, UI maps to `gameui` and `*.screen.yaml`, and binding overrides are distinguished from save slots. The guide includes examples for a system unit test, an `nsgotest` loop test, a replay assertion, and a `gametest` golden image assertion. Features without a counterpart name their tracking issues rather than implying an API exists.

## Alternatives considered

A short table with only the original Unity concepts would be easier to maintain, but it would leave package-oriented users without an entry point. A separate package page would duplicate the migration context, so the map stays in the guide and links to the owning package pages.

## Consequences

Both language versions must be updated together when a linked package or API changes. The guide now acts as an index for package parity and testing choices, while the linked package pages remain authoritative for schemas and APIs.
