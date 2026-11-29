### Fixed

- The release package scan accepts the editor packages nsgo build writes: the `usr/bin` links in the `.deb` and `.pkg.tar.gz` are recorded and their targets checked instead of failing every Linux release, the `.AppImage.zsync` header is scanned, the macOS and Windows contents are scanned from the directories their `.dmg` and `-setup.exe` are built from, the log says how many text files, binaries (secret rules only) and links each package held, and a manual upload scans with the release tag's rules (#1951).
