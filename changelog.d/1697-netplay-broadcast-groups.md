### Added

- `pkg/online/netplay`: `SendMany` sends one payload to an ordered peer slice and returns every peer whose send failed, using a transport's `Multicaster` batch path when it has one (`LoopbackTransport` does) and per-peer `Send` otherwise (part of #1697).
- `pkg/online/gameserver`: `Group`, an ordered, concurrency-safe peer set for teams and spectators, and `Room.Broadcast`, both sending in join order with optional exclusions and returning the failed peers (part of #1697).
