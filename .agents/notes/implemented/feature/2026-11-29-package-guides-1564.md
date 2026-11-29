# Agent Note: Stability package guide links

Status: implemented

## Problem

Several packages appeared in the stability table without a guide, so the website could not show their status beside a package guide. The packages reference also sounded like a complete catalog while summarizing only the core packages.

## Decision

Link datatable, KTX2, atlas packing, audio conversion, development state, hot reload, manifest and reference tooling rows to the existing authoritative pages in both languages. Retitle the packages page as a core-package summary and point the index and getting-started guide to the stability table for the complete package catalog. The gametest row remains owned by the testing-guide change in #1565, which links that package to the new testing guide.

## Alternatives considered

Creating one page per small tooling package would duplicate command and format documentation. Leaving rows empty would keep the table parser simple but continue hiding guides from the website, so the existing focused pages are used as the links.

## Consequences

A tooling package move must update both stability tables and the owning guide link. The package summary no longer promises complete coverage, while the stability table remains the source for package-to-guide discovery.
