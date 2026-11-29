### Added

- `pkg/entities`: `Each4[A, B, C, D]` visits the entities carrying four components, driven by the smallest store like `Each2` and `Each3`, in deterministic order with zero allocations, and lets the callback destroy the entity it was handed (#1707).
