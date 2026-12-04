### Fixed

- `template/coop2d`: the template requires the game layer whose `WebSocketTransport.Close` waits for the server to answer its close frame, so a player who leaves a room frees their seat at once instead of after the grace period, and its `game.yaml` is written as version 2, the form that game layer's `game project fmt` keeps.
