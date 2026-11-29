# Agent Note: Persist opaque WebSocket resume tokens

Status: implemented

## Problem

Session resume state lived only inside a client transport object, so a reloaded browser or restarted app could not present it to the server and joined as a new peer while its old session held a seat for the grace period (#1692).

## Decision

`WebSocketTransport.ResumeToken` encodes a version byte, the peer ID (little endian) and the resume secret as unpadded base64url on native and WebAssembly builds. `DialWebSocketResume` decodes the token and seeds the transport's `resumeState` before the first handshake, through the same `dialWebSocket` path `DialWebSocket` uses, so the handshake bytes do not change. A malformed token, one with another version byte, or one naming peer 0 returns `ErrInvalidResumeToken` without dialing. A well-formed token the server no longer honors (grace period over, or secret already rotated by a later handshake) follows the server's existing rule and becomes a fresh join that `Auth.Verify` checks.

## Alternatives considered

- Expose the resume secret directly: rejected because callers should treat the value as one opaque credential and the layout may change.
- No version byte: rejected because the issue already anticipates a server epoch in the token, and a stored token from an older build must be refused rather than misread.
- Change the handshake wire format: rejected because the existing resume fields already carry the required state.

## Consequences

Games persist the token after every welcome and resume from a new client object. The token has the same lifetime and security requirements as the server's grace period. `resume_token_native_internal_test.go` covers resume from a new object, refusal of a rotated token and fallback past the grace period. UDP tokens (`DialUDPResume`), per-peer grace extension (`ExtendGrace`) and a `GOOS=js` test of the WebSocket path remain follow-up work for #1692.
