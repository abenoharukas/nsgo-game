### Added

- Persist completed and interrupted asset-generation jobs under `.game/generated` so validated candidates survive editor restarts without writing into the project before Pick (#1939).
- Pass stable request IDs to generators, poll configured remote task status tools, and add explicit cancellation without cancelling work when the Generated Assets screen closes.
