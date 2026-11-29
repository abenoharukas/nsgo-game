### Added

- `pkg/input`: mapping contexts with `Actions.PushContext`, `PopContext`, `SetContextEnabled` and `Contexts`; an enabled context's bindings consume their physical inputs so contexts of lower priority and the bindings made with `Bind` do not see them (#1723).
- `pkg/input`: vector actions with `Actions.BindVector` and `Vector`, which read two axes as a `math2d.Vec2` scaled back to length 1 unless `VectorBinding.Raw` is set (#1723).
