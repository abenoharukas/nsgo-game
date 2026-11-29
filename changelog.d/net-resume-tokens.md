### Added

- `pkg/online/netplay`: `WebSocketTransport.ResumeToken` returns an opaque base64url credential and `DialWebSocketResume` presents it from a new client object, so a reloaded page or restarted app resumes its session within the server's grace period on native and WebAssembly builds; a malformed token returns `ErrInvalidResumeToken` (#1692).
