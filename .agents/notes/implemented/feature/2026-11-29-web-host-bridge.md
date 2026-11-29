# Agent Note: Web host bridge contract

Status: implemented

## Problem

Embedding pages had no shared event names for pausing and muting a game or observing loading and gameplay lifecycle.

## Decision

`pkg/hostbridge` registers `pause`, `resume`, `mute`, and `unmute` host events, maps them to `game.Loop` and `sound.Mixer`, and posts stable loading and gameplay event names with a `{loaded,total}` payload for progress.

## Alternatives considered

Having each template register ad-hoc host events would fragment portal integrations. Calling platform JavaScript directly would bypass NSGo's host abstraction and fail on non-web targets.

## Consequences

Games can expose one host contract to portals and embedding pages. Asset groups and templates still need to call the bridge methods at their lifecycle boundaries.
