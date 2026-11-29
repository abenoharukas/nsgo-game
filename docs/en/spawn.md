# Spawn director

`spawn.Document` and `spawn.Director` provide deterministic versioned wave schedules for shooters and survivors-like games. `Director.Step` emits `Spawn` values without creating entities, enforces `maxLive`, and uses `RingPosition` to place events outside the camera rectangle. Save `Director.State` with game replays or saves.
