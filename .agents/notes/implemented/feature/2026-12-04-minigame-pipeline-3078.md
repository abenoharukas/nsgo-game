# Agent Note: Mini-game export pipeline

Status: implemented

## Problem

The game layer only accepted mini-program target names, so projects could not declare the WeChat or Douyin mini-game targets that NSGo provides. Asset delivery collapsed their subpackages and release/editor target validation rejected a `minigame` preset.

## Decision

The project schema treats `minigame` as a first-class experimental platform and accepts `minigame_wechat` and `minigame_douyin`. Asset packing keeps subpackages for both target prefixes and emits the same vendor manifest stubs and platform extensions used by the corresponding mini-program targets. Release planning, CLI target validation and editor publication resolve the new targets while retaining the existing destination and `nsgo publish miniprogram` upload path.

## Alternatives considered

Keeping mini-game targets as aliases of `miniprogram` would avoid schema changes, but it prevents per-platform presets and makes release planning lose the target name needed by NSGo and the vendor tools.

## Consequences

Projects can place groups in mini-game subpackages before NSGo applies package caps. Existing mini-program behavior remains unchanged. The editor uses the same WeChat/Douyin credentials and destinations, selecting a `minigame_*` target when present.
