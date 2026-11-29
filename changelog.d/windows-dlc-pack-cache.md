### Fixed

- `game/assets`: on Windows a pack that `DLCManager.Fetch` mounted from a `DirPackCache` no longer locks its cache file, so a pack that fails re-verification or no longer suits the app build is removed from the cache, and the cache directory can be deleted, while a mount is still open.
