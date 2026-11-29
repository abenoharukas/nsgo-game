# Agent Note: No engine comparisons outside the migration guides

Status: implemented

## Problem

The repository and its issues explained many features by pointing at other engines, frameworks and backend products: doc comments such as "as Godot's EditorPlugin does", JSON Schema descriptions generated from them, docs pages and changelog entries that described a feature as another product's counterpart, notes that cited another project's source as the design to follow, and issue bodies whose Context was a description of another product. The owner wants the project to describe its own design on its own terms, so a reader can understand a feature without knowing another tool.

## Decision

Text in this repository and its issues states what our packages, files and commands do and why, without naming other engines, frameworks or backend products as a comparison, reference or design source.

- The per-engine migration guides (`docs/en/from-*.md` and `docs/zh/from-*.md`: Godot, Unity, Unreal Engine, Ebitengine, GameMaker, Construct, RPG Maker) stay, with their links from the README, the docs overviews and the website. Mapping another engine's concepts onto ours is their purpose, so they are the one place where those engines are named, and issue acceptance items that keep a guide's rows current stay as well.
- Doc comments, the other docs pages, `CHANGELOG.md`, changelog fragments and notes are reworded; the JSON Schemas under `website/public/schemas` are regenerated from the reworded comments with `go run ./tools/gameschema`.
- Names stay where they are the feature itself: platforms and services we integrate with (Steam, Epic Online Services, WeChat, Douyin, the App Store, web portals), file formats and tools whose output we read or write (Tiled, LDtk, Aseprite, TexturePacker, glTF, KTX2, VRM, Blender, Mixamo), third-party test fixtures kept byte for byte (the Khronos glTF samples), and license attribution for code that follows another project's algorithm (the Recast pipeline in `pkg/pathfind3d/navbake3d/heightfield.go`).

## Alternatives considered

- Delete the migration guides as well. Rejected: people moving from another engine need the mapping, and it cannot be written without naming that engine; keeping the names inside those pages leaves every other page free of them.
- Keep the comparisons as lookup hints in doc comments ("the counterpart of X's Y"). Rejected: they make the reader learn another product to understand ours, and the guides already serve the reader who knows that product.

## Consequences

- New doc comments, docs, notes and issues follow the same rule; a review that finds "as X does" outside a migration guide asks for the behavior to be stated directly.
- A package change that a migration guide maps still updates that guide's rows, as before.
- Some lookup hints are gone from comments and package docs, such as which other engine's node a component matches; that mapping now lives only in the guides.
