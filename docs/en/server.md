
## Authenticated live inspection

`pkg/online/inspect` provides a read-only admin HTTP contract for match, room, peer, and runtime snapshots. Configure `Authorize` before mounting it. pprof routes are absent by default and are mounted only when `EnablePprof` is true, keeping profiling off the player-facing listener.
