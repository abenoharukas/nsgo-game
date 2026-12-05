# Smoke domain scene format

The scene format now carries a version 4 `smokeDomain` block. This is intentionally a data contract slice: simulation and rendering can consume validated settings later while authored scenes already round-trip deterministically. Validation caps resolution at 128 cells per axis and 2^21 cells, rejects invalid physics and colors, and verifies source shapes and references when object IDs are available.
