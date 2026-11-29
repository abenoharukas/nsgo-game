# 生成导演

`spawn.Document` 与 `spawn.Director` 为射击和幸存者类游戏提供确定性的带版本波次计划。`Director.Step` 只输出 `Spawn` 而不创建实体，强制执行 `maxLive`，并用 `RingPosition` 把事件放在摄像机矩形外。把 `Director.State` 与游戏存档或回放一起保存。
