### Added

- `pkg/tags`: a versioned YAML registry of dotted, hierarchical gameplay tags with implied parents, reference-counted tag containers, and strict nestable `all`/`any`/`none` queries (`ParseQueryNames`) that match parent tags without allocating; load errors name the line and field (#1720).
