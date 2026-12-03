# Agent Note: Mini-game export pipeline

Status: implemented

## Problem

The game layer only accepted mini program targets, so a project could not declare the WeChat and Douyin mini game targets (`minigame_wechat`, `minigame_douyin`) that nsgo-dev/nsgo#3099 adds to `nsgo build`. A mini game differs from a mini program in ways the game layer touches: NSGo writes it to `dist/releases/minigame/<platform>`, builds and uploads it with the AppID under `minigame.appid` (a mini game is registered apart from its mini program), runs a `game.js` on a WebGL canvas with a 4 MB main package, and lays out its own asset subpackages from `minigame.subpackages`, keeping the Go module in a subpackage named `nsgo-app`.

## Decision

`minigame` is an export preset platform with the two targets, in `project.Platforms`, the gamecli target lists, the published schemas and `releaseplan.Experimental`. The editor derives the uploaded target from the row's platform (`miniPublishTarget`): a minigame row uploads `minigame_<provider>` and refuses a provider whose target its preset does not build, rather than falling back to the mini program target, and a minigame preset whose targets do not expand defaults to WeChat. The AppID of a minigame row is read from and saved to `minigame.appid` (`NSGoSettings.MiniGameAppID`, `project.SetNSGoMiniGameAppID`, `Editor.SetMiniGameAppID`); an AppID typed with a key goes there only when every row pointing at that destination is a mini game's, so a project with only mini programs keeps its previous behavior.

Asset subpackages: NSGo lays out a mini game's subpackages itself, and `game release` runs `ApplyLayout` on `dist/<name>-<version>-<target>`, a directory NSGo does not write for mini games, so the game layer does not move NSGo's mini game files. The game layer keeps planning and checking the preset's `delivery` for minigame targets as it does for mini programs, and refuses a delivery subpackage named `nsgo-app` there so a plan never takes the name NSGo reserves.

## Alternatives considered

Choosing the target from `req.Targets` alone, as the first version did, silently uploaded the stale mini program project when a minigame row was pointed at a provider it did not build. Writing the typed AppID to `miniprogram.appid` for both kinds would give a mini game project the mini program's AppID, which NSGo only accepts with a warning and the developer tool does not open as a game. Mirroring `delivery.subpackages` into `minigame.subpackages` in `nsgo.yaml` would let one file drive both layouts, but it rewrites a file NSGo owns on every release and was left for when the two layouts are reconciled.

## Consequences

The game layer accepts presets an NSGo without nsgo-dev/nsgo#3099 refuses, so this change waits for that PR and the `go.mod` bump. The upload key is still stored per destination, so a project that ships both a mini program and a mini game to the same platform shares one key slot. Preview on phone stays mini program only; mini game preview is a separate change.
