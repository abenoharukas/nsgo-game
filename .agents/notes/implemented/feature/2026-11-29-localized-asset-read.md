# Agent Note: Localized asset read helper

Status: implemented

## Problem

`l10n.AssetCatalog` resolved locale variants but every caller still duplicated fallback lookup and filesystem reads.

## Decision

`AssetCatalog.Read` resolves a logical name through the existing BCP-47 fallback chain, reads the chosen path from an `fs.FS`, and returns both bytes and `ResolvedAsset` metadata.

## Alternatives considered

Making `AssetCatalog` own an assets.Manager would couple localization to one runtime loader. Returning only bytes would hide whether a fallback locale was selected.

## Consequences

Asset loaders can use one helper and selectively reload groups after locale changes. Manifest validation and assets.Manager integration remain follow-up work.
