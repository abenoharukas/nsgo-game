# Agent Note: loading byte progress

Status: implemented

## Problem

Loading screens could only expose file-count progress while decoded byte estimates were already available in group stats.

## Decision

Add `Group.ByteProgress` as a render-neutral loaded/total byte pair. Existing mount retry behavior remains documented and stable.

## Consequences

Templates can present byte-based progress without coupling UI to asset internals.

## Alternatives considered

- Re-read source file sizes, which misses decoded atlas and audio memory.
- Replace count progress globally, which would break existing screens.
