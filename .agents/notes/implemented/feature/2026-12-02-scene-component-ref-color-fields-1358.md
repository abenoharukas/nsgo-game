# Agent Note: Typed object, scene, resource, and color component fields (#1358)

Status: implemented

## Problem

Scene component fields could only declare primitive, list, or 2D shape kinds (`FieldBool`..`FieldPolygon`), forcing cross-object IDs, scene/resource paths, and hex colors to be stored as untyped `FieldString` values. Even after [per-field property drawers](../architecture/2026-12-02-editor-field-drawer-hint-contract-1278.md) added presentation-only `Field.Editor` hints, a typo in a target object ID, a moved resource file, a mismatched resource type, or a malformed color string still passed `game check` and failed at runtime, and every component's `Spawn` callback had to repeat color parsing and object lookup manually.

## Decision

`pkg/sceneformat` adds four typed `FieldKind` values (`FieldObject`, `FieldScene`, `FieldResource`, `FieldColor`) and `Field.ResourceKind`, paired with validation, runtime decoding, tooling integration, editor automation, and JSON Schema generation:

### Storage vs. runtime decode split

- **YAML/storage normalization (`Field.check` / `ComponentRegistry.CheckField`)**: All four new kinds store plain YAML strings on disk so saved scenes remain human-readable and round-trip deterministically:
  - `FieldObject`: object ID string (empty allowed for unset; `CheckField` also accepts `ObjectRef` and normalizes to `.ID`).
  - `FieldScene`: empty or a valid slash-separated project-relative path (`fs.ValidPath`, no backslashes) ending in `.scene.yaml`/`.scene.yml`.
  - `FieldResource`: empty or a valid slash-separated project-relative path (`fs.ValidPath`, no backslashes). `Field.ResourceKind` is accepted only on `FieldResource` and must contain no spaces or control characters.
  - `FieldColor`: empty or strict `#rrggbb` / `#rrggbbaa` hex (`ColorHexPattern`); `CheckField` also accepts `core.Color` defaults and formats them to hex.
- **Runtime decode (`ComponentRegistry.Resolve`)**: Decodes `FieldObject` to `sceneformat.ObjectRef{ID}` and `FieldColor` to `core.Color` (`core.Color(0)` when empty, via `ParseHexColor`), while `FieldScene` and `FieldResource` remain validated `string` paths.
- **Scene validation & instanced prefixing**:
  - For self-contained scenes (`!doc.RefersToScenes()`), `ParseWith` (`checkComponentNodes`) and `ValidateComponents` verify every non-empty `FieldObject` (including non-empty defaults when omitted) names an object in the scene.
  - `ResolveWith(doc, scenes, ResolveOptions{Components: reg})` rewrites every non-empty `FieldObject` on an instanced scene's objects with `<instanceID>/` before applying instance `Overrides` (so overrides can target outer scene objects without being prefixed), then runs `ValidateComponents` on the resolved scene. `BuiltScene.Instantiate` likewise prefixes internal `FieldObject` IDs while leaving outer-scene references intact.
- **Two-pass entity spawn for forward references**: Extending [ComponentType.Spawn ordering and rollback contract](2026-11-27-component-type-spawn.md), `ObjectRef` gains `Entity entities.Entity` (`json:"-"` so MCP JSON serialization stays unchanged). `SpawnEntitiesWith`, `BuiltScene.Instantiate`, and `InstancePool.Spawn` now run two passes: Pass 1 creates all entities, sets `Transform2D`, attaches `ObjectRef{ID, Layer, Entity}`, and links `Hierarchy2D`; Pass 2 populates `ObjectRef.Entity` and `ObjectRef.Layer` on every `FieldObject` entry in `fields` (resolving forward and cross-layer references) and invokes `ComponentType.Spawn` in the same deterministic depth-first, sorted-component order with full reverse-order rollback on error.
- **Tooling (`assetcheck`, `refs`, `editor`, `jsonschema`, `gameschema`)**:
  - `assetcheck.CheckWith` validates `FieldObject` (including against resolved scenes and overrides), `FieldScene` (file existence + `sceneformat.Parse`), `FieldResource` (file existence + parsing as `ResourceKind` across all `pkg/resource` kinds, plugin kinds, and asset kinds such as `image`, `particles`, `model`, `atlas`, `tileset`, `states`, `cutscene`, `screen`, `gridmap`, `terrain`, `foliage`), and `FieldColor` with exact file, line, column, object, component, and field diagnostics.
  - `refs.ScanOptions` and `refs.IndexOptions` accept `Components *sceneformat.ComponentRegistry` (`PlanMoveWith` forwards `ScanOptions`). When `Components` is nil (such as CLI `game mv` and `game index`), `refs` falls back to scanning scalar component fields holding known scene/resource YAML suffixes, indexed paths, or existing project files without false positives on object IDs or plain strings.
  - `pkg/editor` wires `FieldObject`, `FieldScene`, `FieldResource` (filtered by `ResourceKind` extensions), and `FieldColor` to the built-in `object`, `asset`, and `color` drawers automatically when `Field.Editor` is empty, rewrites `FieldObject` references (including `instance/child` prefixes and overrides) inside `SetObjectID`'s single undo step, and rewrites `FieldScene`/`FieldResource` fields in `MoveFile`.
  - `pkg/jsonschema` adds draft-07 `Pattern` marshaling and regex validation; `sceneformat.ComponentTypeSchema` and `tools/gameschema` emit `ColorHex` with `pattern: ColorHexPattern` and `ObjectRef`/`SceneRef`/`ResourceRef` string definitions with format notes across `scene.v1.json`..`scene.v4.json`.

## Alternatives considered

- **Decoding `FieldColor` and `FieldObject` inside `CheckField` instead of `Resolve`**: Rejected because `Editor.SetComponentField` writes `CheckField`'s return value directly back into `ObjectDoc.Components` for YAML serialization and inspector display, which requires plain strings on disk and in `FieldRef.Get()`. Keeping YAML normalization in `CheckField` and runtime decoding in `Resolve` preserves lossless round-trips and keeps existing drawers working with strings.
- **Keeping single-pass entity creation in `SpawnEntitiesWith` and resolving `FieldObject` lazily via `World` queries**: Rejected because forward references (such as a door declared before its switch) would arrive with `entities.Zero` inside `ComponentType.Spawn`, defeating the purpose of storing target `entities.Entity` values directly in component state during spawn. Two-pass creation preserves deterministic `Spawn` order and atomic reverse-order rollback while making every target entity available immediately.
- **Requiring a Go `ComponentRegistry` for `refs.PlanMove` and `refs.PlanIndex`**: Rejected because the standalone `game mv` and `game index` CLI commands cannot link a game's Go component registrations. Supporting an explicit registry via `ScanOptions.Components` alongside a safe path/index fallback lets both library callers and CLI commands rewrite component file references reliably.
- **Replacing `Field.Editor` hints with the new kinds**: Rejected because `Field.Editor` still serves presentation-only hints (`multiline`, `angle`, `object:<component>`, custom plugin drawers) on both `FieldString` and the new typed kinds.

## Consequences

- **Benefits**: Cross-object, scene, resource, and color wiring in YAML scenes is statically checked with exact file and line diagnostics, survives object renames and file moves, gets rich inspector pickers automatically without extra hints, and delivers typed `ObjectRef` (with live `entities.Entity`) and `core.Color` values directly to `ComponentType.Spawn`.
- **Costs**: `SpawnEntitiesWith` allocates a small `layerByID` map and creates all scene entities before invoking the first `ComponentType.Spawn` (still rolled back atomically in reverse order if any `Spawn` fails), and `Resolve` callers that want instanced `FieldObject` prefixing must call `ResolveWith` with `ResolveOptions{Components: reg}`.
