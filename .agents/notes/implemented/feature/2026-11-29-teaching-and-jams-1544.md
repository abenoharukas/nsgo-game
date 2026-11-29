# Agent Note: Teaching and game jam guide

Status: implemented

## Problem

Templates and shipping instructions described individual commands but did not give a class or jam organizer an offline setup, scope guide, 48-hour plan, or web-upload checklist.

## Decision

Add equivalent English and Chinese teaching-and-jams guides. They explain warming Go and module caches, the `GOPROXY=off` boundary, template scope, a two-day edit-test-ship loop, local Web testing and itch.io preparation, and organizer checks. Link the guide from the index and templates pages while keeping detailed platform packaging in the shipping guide.

## Alternatives considered

Adding the checklist to `getting-started.md` would reach newcomers but would mix classroom logistics with the first-project path. A separate page keeps the operational timeline discoverable without expanding the core tutorial.

## Consequences

The guide's pinned version example must be revised when the supported Go or NSGo release changes. Offline instructions describe cache requirements and the commands that still need network access, while actual upload credentials remain the organizer's responsibility.
