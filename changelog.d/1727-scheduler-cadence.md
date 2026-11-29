### Added

- `game/pkg/entities`: the `Every(n)` system option runs a system on its first step and then every `n`th scheduler step, passing it the `dt` accumulated since its previous run, deterministically and without allocations (#1727).
