# visualnovel template

The `visualnovel` template is a complete, deterministic sample project that can be copied with `game new -template visualnovel` or initialized from `github.com/nsgo-dev/game/template/visualnovel`.

## What it shows

- A fixed-step game loop with input from keyboard, mouse, touch and controller where the game supports it.
- Game rules kept in a small, testable model and authored data in versioned YAML.
- A native HUD, save data and headless `nsgotest` coverage for the main play loop.

## Where to change it

The project lives under `template/visualnovel/template`. Start with `game.go` and the README, then edit the data files and run `go tool nsgo test ./...`. Use `go tool nsgo dev` to play it while changing the code.
