# Agent Note: Adaptive music resource format

Status: implemented

## Problem

Music resources could not describe bar-synced clips, layered stems or deterministic playlists.

## Decision

Add a versioned `music` resource with BPM, clips, transitions and optional playlist order/crossfade/seed. All source and stem paths are validated as project-relative text paths.

## Alternatives considered

- Encoding adaptive music in game code would prevent editor/resource tooling from inspecting transitions.
- Reusing a generic sound list would lose bar timing and stem synchronization fields.

## Consequences

Audio runtime code can load one stable resource contract for adaptive pieces. Audio-clock scheduling, stem playback and transition execution remain follow-up work.
