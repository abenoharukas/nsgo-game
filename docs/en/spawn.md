# Spawn director

`spawn.Document` and `spawn.Director` provide a deterministic, versioned wave schedule for shooters and survivors-like games. `Director.Step` emits `Spawn` values without creating entities, enforces `maxLive`, and uses `RingPosition` to place events outside a camera rectangle. Save `Director.State` with the game save or replay.
