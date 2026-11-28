# Agent Note: Named debug monitors

Status: implemented

## Problem

The profiler exposed timing scopes but no bounded series for game-defined
counters such as live entities, particles, physics bodies, or network bytes.
Developers had to add temporary logging to identify leaks and long-running
growth.

## Decision

`gamedebug.Monitors` owns a fixed-size ring per named scalar callback. A
`RecordFrame` call samples each registered callback once. `Series` returns
chronological snapshots with a stable name and unit, while `Reset` clears
samples without removing registrations. `Options.Monitors` attaches the
registry to an overlay, and release builds expose a no-op API.

The first slice keeps the public data source independent from the editor and
MCP transport. Those consumers can read the same snapshots in follow-up work,
while game code can start registering stable monitor names immediately.

## Alternatives considered

- Adding one hard-coded counter field for each subsystem was rejected because
  games also need custom counters and new subsystems would expand the contract.
- Recording unbounded samples was rejected because a debug overlay must remain
  bounded during long playtests.

## Consequences

Named counters now have a deterministic, bounded in-process history and can be
used by custom views without log parsing. Callbacks execute on the frame
recording path, so they must be cheap and side-effect free. Profiler-panel and
MCP presentation, plus built-in subsystem adapters, remain follow-up work.
