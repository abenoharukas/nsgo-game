# Physics floor snap

Status: implemented

`World.MoveAndSlideWith` now accepts a bounded floor snap distance and reports resolved velocity and last motion. The zero value preserves existing behavior. The snap is applied only in grounded mode after a step without a floor contact.
