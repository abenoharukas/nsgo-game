### Added

- The editor maps each MCP generator tool's advertised schema onto the canonical generation parameter vocabulary (`pkg/tooling/genparams`): requests are validated against the tool's types, enums, bounds and required fields before any paid call, Generated Assets renders a control per declared parameter (primary: aspect ratio or size, background, duration, loop; the rest under Advanced), a generator entry may carry a `params:` override from canonical key to wire key, and `.source.yaml`-bound vary, refine and regenerate calls carry the chosen values (#1940).
