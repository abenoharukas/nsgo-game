### Fixed

- `game/online/leaderboard/selfhost`: on Windows a `FileStore.Save` whose write or flush fails no longer leaves the score in the period file, because the file is no longer opened in append mode, which on Windows forbids truncating it.
