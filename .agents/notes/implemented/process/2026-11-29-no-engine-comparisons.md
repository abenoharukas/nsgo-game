# Agent Note: No engine comparisons in docs, code or issues

Status: implemented

## Problem

The repository and its issues explained many features by pointing at other engines, frameworks and backend products: doc comments such as "as Godot's EditorPlugin does", JSON Schema descriptions generated from them, seven per-engine migration guides in `docs/en` and `docs/zh` linked from the README, the docs overview and the website, notes that cited another project's source as the design to follow, and issue bodies whose Context was a description of another product. The owner wants the project to describe its own design on its own terms, and a reader to be able to understand a feature without knowing another tool.

## Decision

Text in this repository and its issues states what our packages, files and commands do and why, without naming other engines, frameworks or backend products as a comparison, reference or design source.

- The per-engine migration guides (`from-godot`, `from-unity`, `from-unreal`, `from-ebitengine`, `from-gamemaker`, `from-construct`, `from-rpgmaker`) are deleted, with the README row, the "Coming from another engine" section of both docs overviews, the website sidebar group and the home page links. The notes that recorded how two of those guides were written are deleted with them.
- Doc comments, docs pages, `CHANGELOG.md`, changelog fragments and notes are reworded; the JSON Schemas under `website/public/schemas` are regenerated from the reworded comments with `go run ./tools/gameschema`.
- Names stay where they are the feature itself: platforms and services we integrate with (Steam, Epic Online Services, WeChat, Douyin, the App Store, web portals), file formats and tools whose output we read or write (Tiled, LDtk, Aseprite, TexturePacker, glTF, KTX2, VRM, Blender, Mixamo), third-party test fixtures kept byte for byte (the Khronos glTF samples), and license attribution for code that follows another project's algorithm (the Recast pipeline in `pkg/pathfind3d/navbake3d`).

## Alternatives considered

- Keep the migration guides and reword everything else. Rejected: each guide is a table of another engine's concepts mapped to ours, so it cannot be written without naming that engine, and keeping it would keep the comparison as the entry point for new readers.
- Replace the guides with one generic "moving from another engine" page. Rejected for now: the concepts it would cover (scenes, resources, events, input, export) are already the subject of the package guides, and a generic page would only restate them.

## Consequences

- People who know another engine no longer get a mapping table; they start from `getting-started.md`, the tutorial and the package guides like everyone else.
- New doc comments, docs, notes and issues follow the same rule; a review that finds "as X does" asks for the behavior to be stated directly.
- Links to the deleted pages from outside the repository (search engines, old releases' docs) stop resolving on the website.
