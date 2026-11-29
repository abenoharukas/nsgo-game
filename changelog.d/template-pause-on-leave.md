### Fixed

- `template/rhythm`, `template/shmup2d` and `template/visualnovel`: going to the background pauses the chart or run through the game's own pause menu again, instead of a loop pause nothing lifts, which left the game frozen after it came back.
- `game new` projects ship the `.vscode/launch.json` attach configuration the template READMEs describe, and `game check` leaves `.vscode` out of its template residue warnings.
