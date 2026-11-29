# Agent Note: Versioned skill resource path regression

Status: implemented

## Problem

The editor and proxy served the versioned `skill://nsgo-game/` resources from embedded files and already rejected missing files. The resource test did not explicitly protect the URI boundary against traversal or a different skill namespace.

## Decision

Extend the resource contract test with parent-directory, normalized-parent and cross-namespace URIs. All must fail while every embedded skill file continues to round-trip byte-for-byte. The existing path normalization and embedded filesystem remain the source of truth.

## Alternatives considered

Adding a second URI parser would duplicate the serving logic and risk accepting a path the proxy rejects. Testing only `skill_get` would miss clients that read resources directly.

## Consequences

Future changes to skill serving or proxy forwarding must preserve namespace and path confinement. Valid versioned resource reads remain unchanged.

## Verification

`go tool nsgo test ./pkg/editor/editormcp -- -run TestSkillResourcesReturnTheEmbeddedFiles` and `go tool nsgo check ./pkg/editor/editormcp` pass.
