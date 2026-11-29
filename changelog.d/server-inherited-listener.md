### Added

- `pkg/online/netplay`: `ServeWebSocket` serves WebSocket clients on a listener the caller opened or inherited, and `WebSocketServer.StopAccepting` closes the listener while connected sessions keep playing, so a replacement process can take over the port without refusing new players (#1698).
