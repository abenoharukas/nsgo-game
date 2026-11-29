# Agent Note: loading byte progress

Status: implemented

## Problem

Loading screens could only expose file-count progress while decoded byte estimates were already available in group stats.

## Decision

Add `Group.ByteProgress` as a render-neutral loaded/total byte pair. Existing mount retry behavior remains documented and stable. A second branch for #1575 added `Group.BytesLoaded` and `Group.BytesTotal` over the same estimates; they were removed before any release so a group has one byte-progress API, and one call returns a loaded count and total from the same snapshot.

## Consequences

Templates can present byte-based progress without coupling UI to asset internals.

## Alternatives considered

- Re-read source file sizes, which misses decoded atlas and audio memory.
- Replace count progress globally, which would break existing screens.
