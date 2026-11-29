### Fixed

- Templates: every template requires a version of the game layer that builds against NSGo v0.4.0, so a game made with `game new` or `nsgo init -template` builds again instead of failing in `pkg/input` and `pkg/text` on `v0.3.0-rc.1`.
