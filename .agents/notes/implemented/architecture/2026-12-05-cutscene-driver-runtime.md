# Runtime driver tracks

## Decision

Evaluate built-in `driver` tracks during timeline pose application, after activation and before IK/camera. Expressions resolve timeline values, object channels, aliases, and deterministic math functions. Results are written through the same numeric channel path as animation tracks, including blend weights and 3D object synchronization.

## Why

The format contract already reserved driver tracks, but runtime evaluation was absent. Keeping evaluation in the cutscene package avoids changing the shared expression language while allowing timeline-specific variables and functions.

## Tradeoffs

Expressions are parsed per track during evaluation and invalid/runtime errors are skipped for that frame. A later optimization can cache parsed expressions after scene binding; correctness and deterministic seek behavior take priority for this follow-up.
