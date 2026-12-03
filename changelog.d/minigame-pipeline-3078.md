### Added

- `game`: export presets, `game release`, asset delivery and the editor's Review uploads accept the WeChat and Douyin mini game platform `minigame` and its targets `minigame_wechat` and `minigame_douyin`, which need an NSGo with nsgo-dev/nsgo#3099. A mini game row uploads its `minigame_<platform>` target with the AppID from `minigame.appid` in `nsgo.yaml` (`SetMiniGameAppID`), refuses a destination its preset does not build, and a delivery subpackage named `nsgo-app`, which NSGo keeps for the mini game's Go module, is refused (#3078).
