# Small downloads and fast starts

A fast first frame comes from choosing what the initial package must contain. Keep the first group small, load the rest after the game is usable, and measure every release with the same budget files. This page connects the resource, web and package-size guides.

## Put only startup data in the module

Files embedded with `//go:embed` become part of the Go module. On the web they arrive with the module before the first frame and decoded data stays in memory for the session. Use embedding for a small boot screen, fonts or a few UI sprites that the game needs before `resources/` is available.

Runtime content belongs in `resources/`. An `asset:` URI is fetched through `core.Scope.ReadAsset`, and `assets.Manager` loads it in a named group without blocking the engine goroutine. The same URI works on desktop, mobile and web, where the browser can fetch a file only when its group needs it. See [Assets](assets.md) for the manager and group API.

```go
mgr := assets.NewManager(cx)
boot := mgr.Group("boot").
	AddImage("title", core.Src("asset:ui/title.png")).
	AddSound("confirm", audio.Source{URI: "asset:ui/confirm.m4a"})
level := mgr.Group("level-1").
	AddAtlas("hero", "asset:hero/hero.json", core.Src("asset:hero/hero.png")).
	AddCustom("map", "asset:levels/level-1.yaml", loadLevel, nil)
```

Do not embed a complete asset directory as a shortcut. It turns every image, sound and level into first-launch bytes even when a player never reaches that content.

## Make the first group visible quickly

Mount `assets.LoadingScreen` around the first group. It starts the load, exposes a reactive progress bar and calls `OnReady` only after every item succeeds. Keep this group to the title screen, input prompts, the font used there and the first playable scene.

```go
return assets.LoadingScreen{
	Group:  boot,
	OnReady: func() { showTitle = true },
	View: func(progress float64, err error) core.Node {
		return core.Text{Content: fmt.Sprintf("Loading %.0f%%", progress*100)}
	},
}
```

After the first frame, call `level.Load` while the player is in a menu or a previous level. Show the same progress signal when a transition needs to wait. Release a group after its scene ends so decoded images, sounds and custom values can be collected.

Register optional groups before loading them. The registration itself does not read files, so a game can describe all scenes at startup while fetching only the group it enters.

## Keep large content out of the base package

Use a signed DLC pack when content should be downloadable after install. `game assets` produces the encoded `resources/` files, and `game dlc` writes a deterministic ZIP plus a manifest. At runtime, `assets.NewDLCManager` verifies the size, SHA-256 and Ed25519 signature before mounting a pack on a group. A `PackCache` resumes interrupted downloads and serves a verified pack without a network request when it is already cached. Keep the public key in the game and keep the signing key in CI secret storage. The [Assets DLC section](assets.md#downloadable-content-dlc) describes the manifest and limits.

For a CDN-hosted collection of individual files, configure `assets.remote` in `game.yaml`. The asset build writes content-hashed paths and a versioned `remote.yaml` manifest. A remote cache verifies each response before saving it and can serve a cached group offline.

On iOS and Android, omit desktop-only files with `mobile.exclude_resources` in `nsgo.yaml`. This affects mobile packages while the same resources remain available to desktop and web builds.

## Make web launches repeatable

Set `web.offline: true` in `nsgo.yaml` for a published web build that should be available after its first online launch. NSGo writes a service worker that caches the release and its resources. Serve the result over HTTPS, or use `go tool nsgo build -target web -run` for a local preview. The first launch still needs the module and the first group, so offline caching does not replace keeping that group small.

`nsgo build` writes Brotli and gzip copies of the WebAssembly module. Configure the host with `Content-Type: application/wasm`, matching `Content-Encoding` and `Vary: Accept-Encoding`; the [Web shipping section](shipping.md#the-web) has host examples. Give an embedded game `allow="autoplay; fullscreen; gamepad"`, and add `allow-pointer-lock` when the game uses pointer lock.

## Choose compact asset encodings

- Convert music and long sound effects to AAC (`.m4a`) or MP3, and use a bitrate that fits the content. Keep WAV for short effects that need loop points or exact, low-latency playback.
- Use `game assets` to encode textures to KTX2 and pack sprites into atlases. Mipmaps and higher-resolution variants increase bytes, so add them only where a target needs them.
- Bake only the glyphs a font uses. A `chars` list or `charsFrom` string table keeps a bitmap font smaller than a full Unicode atlas.
- Put level data, dialogue and other text in `resources/` so they can be loaded with their scene group instead of arriving in the module.

The audio `format`, `rate`, `channels` and `bitrate` options live under `game.yaml`'s `assets.audio` targets or an asset's `.import.yaml` sidecar. A sidecar overrides the target for one file. See [Project assets](project.md#assets) and [Import settings](formats.md#import-settings-sidecar-files).

## Measure the result

Run the size check from the game's module or repository root. The wasm budget defaults to `benchmarks/web-budget.json` relative to the current working directory. `-budget-mb` replaces only the raw wasm limit. For AAB, APK and IPA it replaces only the total archive limit, while `-abi-budget-mb` replaces the Android per-ABI limit.

```sh
go run github.com/nsgo-dev/game/cmd/game size -kind wasm -budget benchmarks/web-budget.json -wasm dist/game.wasm
go run github.com/nsgo-dev/game/cmd/game size -kind aab release/game.aab
go run github.com/nsgo-dev/game/cmd/game size -kind ipa release/game.ipa
```

CI runs the repository's budget jobs on Depot runners `depot-ubuntu-24.04-4` and `depot-macos-15`. For the full flag table, category limits and report format, see [Package size budgets](package-size-budgets.md).

A useful release sequence is:

1. Load the boot group and show `LoadingScreen`.
2. Enter the title screen while the first level group loads in the background.
3. Mount later levels or DLC only when the player needs them.
4. Build the web package with offline caching when the host supports HTTPS.
5. Run `game size` for every package and keep the report with the release.
