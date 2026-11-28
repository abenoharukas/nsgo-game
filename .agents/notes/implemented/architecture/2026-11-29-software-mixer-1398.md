# Agent Note: Stateful software mixer contract

Status: implemented

## Problem

Offline `BusEffect` transforms had no state between audio blocks, so filters and delays could not run as a continuous software bus mix.

## Decision

Add `StatefulBusEffect.Instance(sampleRate, channels)` and `EffectInstance.Process`, with `SoftwareMixer` owning one instance per bus effect and mixing interleaved float PCM into a destination buffer.

## Alternatives considered

- Re-running offline effects per block would reset delay/filter state and produce audible discontinuities.
- Replacing the native mixer globally would impose CPU cost and platform behavior changes on existing games.

## Consequences

Games can opt into deterministic stateful bus processing while native playback remains unchanged. Output-device integration, sends, meters and compressed decoder support remain follow-up work.
