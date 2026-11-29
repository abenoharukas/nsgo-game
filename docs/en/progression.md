# Level progression

`pkg/progression` defines a versioned level pack with unique IDs, one-to-three star targets, and star thresholds for unlocking levels. Its parser refuses unknown fields and invalid thresholds, and `Encode` produces deterministic YAML. The rules are pure data operations, so a game can persist earned stars separately and use the same checks in a level-select UI and a headless test.
