# Agent Note: Match async jobs return on the tick

Status: implemented

## Problem

A dedicated-server `Match.Update` must stay short, but persistence and account work can block. Hand-written goroutines can race match state, complete writes out of order, or disappear when `Runner` stops.

## Decision

`gameserver.Go` runs a function on a worker and queues its callback for the owning match goroutine before a later `Update`. `Match.Serial(key)` keeps jobs for one key in submission order, including callback order. Each match limits accepted jobs with `MaxPending` (256 by default) and reports overflow as `ErrBusy`. Worker panics become `PanicError` values. When the runner's context ends, the match closes admission, drains callbacks for `PendingTimeout` (five seconds by default), and reports unfinished jobs with `context.DeadlineExceeded` before `OnStop` runs.

The primitive stays in `pkg/online/gameserver` and uses only the standard library. It does not add the full server drain lifecycle, transport refusal, room waiting or autosave integration proposed by related issues.

## Alternatives considered

- Let each game start goroutines and post into a channel itself. This leaves callback ownership, queue bounds, serial writes and shutdown ordering inconsistent across games.
- Run blocking functions on the match goroutine. This preserves state safety but makes disk and network latency become tick overruns.
- Cancel worker contexts immediately when `Runner` stops. This can discard a result before its callback runs, so the runner instead gives jobs a bounded drain window.

## Consequences

Blocking work no longer stalls `Update`, and callbacks have one documented ownership goroutine. Per-key queues prevent writes from overtaking one another, and shutdown has a deterministic callback boundary. A job that ignores context can outlive the drain window, but its late result is discarded after the timeout. The callback API must handle `context.DeadlineExceeded` and `ErrBusy` as normal outcomes.
