# Agent Note: Template launch-screen backgrounds

Status: implemented

## Problem

Mobile platforms can show their default launch screen before a template's first dark frame. The templates had no `launch_screen` configuration, so the transition could flash a mismatched color.

## Decision

Every embedded and source template declares `launch_screen.background` and the same `dark.background` in `nsgo.yaml`. The values match each template's first-frame background or clear color. The template registry test checks that every template has both values and that light and dark backgrounds agree.

## Alternatives considered

Using only a light background would leave dark-mode launches mismatched. Adding generated logo images would create a new asset requirement, so this change sets the opaque color and leaves images for game authors.

## Consequences

New projects inherit a matching opaque launch color on iOS and Android 12+. Template authors must update the launch color when changing the first-frame palette.
