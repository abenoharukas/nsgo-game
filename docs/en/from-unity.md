# Coming from Unity

A map from Unity's scenes, GameObjects and components, assets, events, Input System, physics and builds to this layer, with the page that covers each one.

A game here is Go code inside an NSGo component rather than C# scripts attached in an editor. Scenes, prefabs and settings are YAML text with a version field and readable object IDs such as `crate_3` that stay the same from save to save, where a `.unity` file refers to objects by opaque `fileID` numbers, so a change to a scene reads as a small diff. HUD and menus use `gameui` widgets and versioned `*.screen.yaml` files over the game canvas, where Unity would use uGUI or UI Toolkit.

## At a glance

| Unity | Here | Guide |
| --- | --- | --- |
| `FixedUpdate`, `Time.fixedDeltaTime` | `game.Loop.Update(dt)` with a fixed `dt`, `Loop.Rate` | [Loop](loop.md) |
| `Update`, `LateUpdate`, rendering | `game.Loop.Draw(alpha)` and the `core.Canvas` it redraws | [Loop](loop.md) |
| `.unity` scene | YAML scene document (`sceneformat`) | [Editor & Scene Format](editor.md) |
| `SceneManager.LoadScene`, additive loading | `scene.Manager.Switch`, `Push` and `Pop` | [scene](scene.md) |
| GameObject with components, `MonoBehaviour` | `entities.World` entities, components and systems | [Entities](entities.md) |
| `Transform` hierarchy | `scene3d.Node` tree | [scene3d](scene3d.md) |
| Prefab, `Instantiate`, `Destroy` | `entities.Prefab`, `World.Spawn`, `World.Destroy` | [Entities](entities.md) |
| `Resources.Load`, Addressables | `"asset:"` URIs for images and sounds, `assets.Manager` groups over an embedded file system | [assets](assets.md) |
| C# events, `UnityEvent` | `flow.Bus`; `core.Signal` for UI state | [flow](flow.md) |
| Coroutines, `Invoke`, `InvokeRepeating` | `flow.Seq`, `flow.Timers.After` and `Every` | [flow](flow.md) |
| Input System action maps | `input.Actions` | [input](input.md) |
| `Rigidbody2D`, `Collider2D`, joints | `physics` bodies, `RigidWorld`, joints | [physics](physics.md), [2D Rigid Bodies](physics2d-rigid.md) |
| `Rigidbody`, `CharacterController` | `physics3d.World`, `physics3d.CharacterController` | [physics3d](physics3d.md) |
| Build Settings, Player Settings | `nsgo.yaml` and `go tool nsgo build` | [Building and Shipping](shipping.md) |
| `PlayerPrefs` | `core.Storage`, `save` slots | [save](save.md) |
| Editor scripts in an `Editor` folder, editor packages | An `editor.Plugin` compiled into the game's own editor command | [Editor plugins](editor.md#editor-plugins-492-898) |

## Scenes

A scene document is YAML with `version: 1`: a virtual resolution, a background colour, a camera, tilemaps and ordered layers of objects. Each object has an `id`, a transform, an optional sprite, an optional `prefab` path and `components` and `properties` maps for the values you would show in the Inspector. `sceneformat.Parse` refuses unknown fields and bad transforms, `Encode` writes the same bytes for the same scene, and `Build` turns the document into layers ready to draw. See [Editor & Scene Format](editor.md).

At runtime `scene.Manager` decides which scene runs. `Switch` is `LoadScene` with a `Fade`, `Crossfade` or `Wipe` transition; `Push` with a `Transparent` controller lays a pause menu over the current scene, as additive loading of a UI scene would; `Pop` unloads it. Each scene's `Enter` gets a child `*core.Scope`, and loops, timers, sounds and signals made on it are disposed when the scene exits, so a scene leaves nothing behind. See [scene](scene.md).

## GameObjects and components

Unity attaches behaviour to objects; here data and behaviour are apart, as in Unity's DOTS:

- An `entities.Entity` is a handle with a generation, so a destroyed one is never mistaken for a new one (Unity's "destroyed object" checks).
- Components are plain Go structs: `entities.Set(world, e, Health{HP: 10})`, `Get`, `Has` and `Remove`.
- A `MonoBehaviour`'s `FixedUpdate` becomes a system that runs over every entity with the components it needs (`entities.Each2[Position, Velocity]`). `Scheduler.AddSystem` with `Before` and `After` fixes the order, where Unity uses Script Execution Order.
- A prefab is an `entities.Prefab`: `With` adds a component value, `Clone` makes a variant, `Spawn` and `SpawnN` instantiate.

See [Entities](entities.md). For 3D transforms, `scene3d.Node` holds a parent, children and a local position, rotation and scale; sockets stand in for attaching a weapon to a bone, and `FindByName` and `FindByTag` for `GameObject.Find` and tags. See [scene3d](scene3d.md).

Coordinates differ from Unity's. 2D drawing and 2D physics use screen space: X right, Y down, rotation clockwise, units in points. 3D is right-handed with Y up and `-Z` forward, while Unity is left-handed with `+Z` forward, so negate Z when you move positions and look directions across. One 3D unit is a metre in both. See [math3d](math3d.md) and [3D Models from Blender](3d-models-blender.md).

## Assets

Images and sounds loaded at runtime live in `resources/` and open by `"asset:<path>"`, such as `core.Src("asset:hero.png")`, on every target, as `Resources.Load` paths do. Data that `assets.Manager` reads itself, such as atlas JSON, raw bytes and your own parsed files, comes from the file system you give it: embed it with `//go:embed` and pass `assets.NewManager(cx, assets.WithFS(fsys))`, or pass `WithReadAsset` for custom storage. `assets.Manager` groups assets per scene, loads a group off the engine goroutine with progress you can bind to a loading screen, and releases it when the scene ends, the part of Addressables most games use. See [assets](assets.md).

There is no asset database or `.meta` file. Files are read as their tools write them: TexturePacker and Aseprite atlases ([sprite](sprite.md)), Tiled maps ([tilemap](tilemap.md)) and glTF models ([3D Models from Blender](3d-models-blender.md)). A `ScriptableObject` becomes a versioned YAML resource or data table decoded into a Go struct. `PlayerPrefs` becomes `core.Storage`, and saved games are versioned JSON slots with migrations and a backup in [save](save.md).

## Events

- **C# events and `UnityEvent`** become a typed `flow.Bus`. The event is a struct type: `flow.Subscribe(&bus, func(e EnemyDefeated) {...})` adds a listener and returns the function that removes it, `flow.Publish` raises the event at once, and `flow.Enqueue` with `Bus.Flush` holds events raised during physics until the end of the step. `SendMessage` and string-keyed messaging have no counterpart. See [flow](flow.md).
- **Coroutines** become step sequences that a `flow.Runner` advances on each fixed step, with no goroutines: `flow.Seq(flow.Wait(time.Second), flow.Do(spawn))` is `yield return new WaitForSeconds(1)`, and `flow.WaitUntil` is `WaitUntil`. They pause with the game and replay the same way. `Invoke` and `InvokeRepeating` become `flow.Timers`.
- **Animator state machines** for gameplay become `flow.Machine`; for 3D animation, [anim3d](anim3d.md) has state machines and blend spaces, and [tween](tween.md) covers what DOTween is used for.
- **UI bindings**: a value the HUD shows is a [`core.Signal`](https://pkg.go.dev/github.com/nsgo-dev/nsgo/core#Signal), and a view that reads it re-renders when it changes.

## Input System

An `input.Actions` value is an action map: names bound to inputs, read once per fixed step.

| Unity Input System | Here |
| --- | --- |
| An action with bindings | `actions.Bind("jump", input.TouchRegion(rect), input.MouseButton(core.MouseButtonLeft))` |
| `action.IsPressed()` | `actions.Pressed("jump")` |
| `action.WasPressedThisFrame()` | `actions.JustPressed("jump")` |
| `action.WasReleasedThisFrame()` | `actions.JustReleased("jump")` |
| A 1D axis composite | `actions.BindAxis("move_x", "left", "right")`, then `actions.Axis("move_x")` |
| On-Screen Stick and Button | `input.TouchControls` with a YAML layout |
| Saving rebinding overrides | [`actions.Save` / `actions.Load`](input.md#saving-and-loading-bindings) store only binding overrides in `core.Storage`; `save` slots persist game state separately ([#1628](https://github.com/nsgo-dev/game/issues/1628)) |

Call `actions.Step()` at the start of each update. Bindings today are touch regions, mouse buttons and device motion. Key and gamepad bindings are tracked in [#3](https://github.com/nsgo-dev/game/issues/3); until they land, a key bound with NSGo's `cx.OnKey` can call `actions.Trigger(name)`, which registers the action for one step. See [input](input.md).

## Unity packages and workflows

The package names below are the usual places to start when replacing a Unity package. Each link describes the supported NSGo data format and runtime API.

| Unity package or workflow | NSGo place to start |
| --- | --- |
| ScriptableObject | Versioned YAML resources and typed tables in [resources](resources.md) and [datatable](datatable.md) |
| Timeline | [cutscene](cutscene.md) clips and tracks |
| Cinemachine | Camera nodes and follow/orbit helpers in [scene3d](scene3d.md), with 2D camera and tile workflows in [tilemap](tilemap.md) |
| uGUI / UI Toolkit and rebinding UI | `gameui` widgets and versioned `*.screen.yaml` files in [gameui](gameui.md) |
| Localization package | YAML string tables and locale fallback in [l10n](l10n.md) |
| NavMesh / NavMeshAgent | Bake with [navbake3d](navbake3d.md), then query agents through [world3d](world3d.md) and [ai](ai.md) |
| Terrain | Heightmaps, splat layers and foliage in [world3d](world3d.md), authored with the terrain tools in [editor](editor.md) |
| Splines | Curves and transforms in [math3d](math3d.md), with time-based motion in [tween](tween.md) |
| Profiler | Counters and timing scopes in [gamedebug](gamedebug.md), plus the editor Profiler panel |
| Unity Test Framework | Go tests driven by `nsgotest`, deterministic cases in [replay](replay.md) and [playtest](playtest.md), and image assertions in [gametest](gametest.md) |
| Addressables and remote content | Grouped loading and remote origins in [assets](assets.md), with localized packs in [l10n](l10n.md) |
| Unity Gaming Services | Self-hosted [liveops](liveops.md), [cloudsave](cloudsave.md), [leaderboard-selfhost](leaderboard-selfhost.md), and [accounts](accounts.md) services |
| Shader Graph / VFX Graph | Materials and custom shaders in [render3d](render3d.md), GPU particle effects in [particles](particles.md) |
| Burst / Jobs | Data-oriented systems in [entities](entities.md), with allocation guidance in [gc-and-allocations](gc-and-allocations.md) and cross-run rules in [determinism](determinism.md) |
| Recorder | Save input runs with [replay](replay.md), and capture screenshots or golden PNGs with [gametest](gametest.md) |

Some Unity editor features have no counterpart yet. In particular, package-manager parity and several editor automation surfaces are tracked in [#1637](https://github.com/nsgo-dev/game/issues/1637) and [#1634](https://github.com/nsgo-dev/game/issues/1634). Keep the Unity package in the project while migrating the gameplay path, and record the missing editor step in the issue that covers it.

## Physics

Everything steps on the loop's fixed `dt`, in a fixed order, so the same inputs give the same result run after run (see [Determinism](determinism.md)).

| Unity | Here |
| --- | --- |
| `Rigidbody2D` (dynamic) with `BoxCollider2D` or `CircleCollider2D` | `physics.RigidBody` in a `physics.RigidWorld` |
| `PolygonCollider2D`, `CapsuleCollider2D`, `EdgeCollider2D` | `Polygon` (convex, up to 8 vertices), `Capsule`, `Segment` or `Chain` shapes, built with `NewRigidBody` |
| `HingeJoint2D`, `SpringJoint2D`, `DistanceJoint2D` | `RevoluteJoint`, `SpringJoint`, `DistanceJoint` |
| A kinematic platformer controller | `physics.MoveAndSlide` against a `TileGrid`, with `Grounded` and wall flags |
| `isTrigger` and `OnTriggerEnter2D` | `physics.Trigger` with `OnEnter`, `OnStay` and `OnExit`, run by `World.StepTriggers` |
| `Physics2D.Raycast`, `OverlapBox` | `World.RaycastFirst`, `World.QueryOverlap` |
| Layers and the collision matrix | `Layer` and `Mask` (`LayerMask`) on each body and trigger |
| `Rigidbody` with box, sphere or capsule colliders | `physics3d.World` with `Body` values |
| `CharacterController.Move` | `physics3d.CharacterController.Move`, with slope limits and steps |

See [physics](physics.md), [2D Rigid Bodies](physics2d-rigid.md) and [physics3d](physics3d.md). Moving colliders are boxes, circles, spheres and capsules. For static 3D level geometry, `MeshCollider` maps to `physics3d.TriMeshCollider` added with `World.AddTriMesh`, and `TerrainCollider` to `physics3d.HeightfieldCollider` added with `World.AddHeightfield`.

## Builds

Build Settings and Player Settings become `nsgo.yaml` at the project root: product name, bundle identifier, version, build number, icons and the list of targets. There are no platform modules to install, because Go cross-compiles; iOS and signed macOS builds need a Mac with Xcode.

| Unity | Here |
| --- | --- |
| Play mode | `go tool nsgo dev`, with `-target web`, `ios_simulator` or `android` |
| Build and Run | `go tool nsgo build -run` |
| Build for a platform | `go tool nsgo build -target macos,windows,linux,web,ios,android` |
| Store builds (`.aab`, Mac App Store) | `go tool nsgo build -channel store` |

`go tool nsgo check -target all` vets the game for every target before a release. See [Building and Shipping](shipping.md), and [Getting Started](getting-started.md) for a first project.

## Testing

The Unity Test Framework maps to ordinary Go tests. Keep simulation tests deterministic and run them through the same entry points as the game.

A unit test can construct a world and exercise one system without a window:

```go
func TestDamageSystem(t *testing.T) {
    world := entities.NewWorld()
    // Spawn entities, run DamageSystem, and assert component values.
}
```

A loop test uses `nsgotest` to mount the root view, advance fixed frames and inspect the view:

```go
func TestMenuLoop(t *testing.T) {
    app := nsgotest.Start(t, Root, nsgotest.Size(360, 640))
    app.Advance(3 * time.Second)
    app.Find("game-canvas").Ops
}
```

A replay test loads a committed `.replay.yaml` recording and asserts the final state:

```go
func TestBossReplay(t *testing.T) {
    rec, err := replay.LoadFile("testdata/boss.replay.yaml")
    if err != nil { t.Fatal(err) }
    replay.AssertEndState(t, rec, want, nil, runGame)
}
```

A golden image test renders draw operations with `gametest` and compares a committed PNG:

```go
func TestHUDGolden(t *testing.T) {
    ops := drawHUD()
    gametest.AssertOpsGolden(t, "hud", ops)
}
```

Run the project's tests with `go tool nsgo test`. Use `-update-golden` only when the changed image is intentional. See [nsgotest and headless apps](tutorial-01-empty-project.md), [replay](replay.md), [playtest](playtest.md) and [gametest](gametest.md).
