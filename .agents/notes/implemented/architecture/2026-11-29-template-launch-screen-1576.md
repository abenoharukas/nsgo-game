# Agent Note: template launch screens

Status: implemented

## Problem

Templates opened with platform-default launch screens before dark first frames.

## Decision

Add a shared dark `launch_screen.background` default to each template's nsgo.yaml.

## Consequences

Mobile cold starts transition without a light/default splash flash. Projects can replace the color with their own first-frame palette.

## Alternatives considered

- Leave defaults to each platform, which creates inconsistent flashes.
- Add a logo image, which would require template-specific binary artwork.
