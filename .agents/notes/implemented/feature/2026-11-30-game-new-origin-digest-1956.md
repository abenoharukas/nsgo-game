# Agent Note: Digest copied project origins

Status: implemented

## Problem

Projects copied with `game new -from` recorded their source kind and module but could not identify the exact rendered file set that was copied.

## Decision

`game new -from` computes `origin.digest` with the same deterministic sorted-file SHA-256 listing used by `game library digest`. The digest covers the rendered and rewritten files that are written to the new project, excluding machine-local files before hashing.

## Alternatives considered

- Recording the source directory path is machine-specific and does not identify its contents.
- Hashing only `go.mod` or `game.yaml` misses copied assets and source files.

## Consequences

Tools can compare a copied project's recorded origin to a deterministic file-set digest without exposing the source machine's path. Template origins remain unchanged.
