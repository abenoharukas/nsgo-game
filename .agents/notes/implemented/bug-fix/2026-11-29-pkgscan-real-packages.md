# Agent Note: Package scan against the packages nsgo build really writes

Status: implemented

## Problem

The release package scan (`internal/pkgscan`, second slice of [the repository privacy scan](../process/2026-11-28-repository-privacy-scan.md), #1951) was tested only on synthetic packages, and the real editor packages broke it in three ways:

- Every Linux package failed. NSGo's `.deb` and `.pkg.tar.gz` (`cmd/nsgo/linuxpkg.go` in nsgo v0.4.0) put a symbolic link at `usr/bin/<slug>` with the absolute target `/opt/<slug>/<name>`, one more per command, and the unpacker refused every link.
- The `.AppImage.zsync` beside each AppImage matched no known format and failed.
- macOS and Windows scanned nothing: their only packages are a `.dmg` and a `-setup.exe`, which the scanner logged as skipped and passed.

It also ran the secret rules over no binary file at all, and said so nowhere, and the publish job checked out the dispatching branch, so a manual upload onto an older tag scanned with another rule set than the tag's.

## Decision

- Symbolic and hard links in a `.tar`, `.tar.gz` or `.deb` (and symbolic links in a `.zip`) are recorded, never created on disk, so nothing in the unpack directory can point outside it; their targets get the personal path rule (`repocheck.ScanLinkTarget`). A target of `/opt/...` or `../lib/...` is clean, one under `/home/<name>/` or `/Users/<name>/` fails.
- A `.zsync` file is read up to the blank line that ends its header, which nsgo's `cmd/nsgo/zsync.go` writes as `zsync: 0.6.2` and seven `Key: value` lines; the text rules run over the header, and the block checksums after it are not read as text. A file that does not start with `zsync: `, has a NUL byte in its header or no blank line within 64 KiB fails.
- `.dmg`, `-setup.exe` and `.AppImage` get the secret rules over their bytes, and their contents are covered by scanning the directory nsgo build made them from: `<output>/<name>-<version>-<target>` (`packageDir` in nsgo's `cmd/nsgo/build.go`), which holds the `.app` (`buildDMG` copies it into the image) or the Windows program (`windowsInstallerPlan` walks that directory for the setup's files). The editor job scans one such directory per target and fails when the glob finds other than one. The publish job, which only has the downloaded artifacts, scans their bytes.
- `repocheck.ScanShippedFiles` applies every rule to text files (no NUL byte), only the secret rules to the printable runs of binary files (`repocheck.ScanBinary`, as `strings(1)` would list them), and only the personal path rule to link targets, and returns a `Coverage` count of each. pkgscan prints those counts on every clean line, so the log shows that binaries were not checked for home paths. The release builds compile with `-trimpath` (nsgo's `build.go` adds it to release builds), so their own build paths do not appear in them.
- The publish job checks out `refs/tags/<tag>` and verifies HEAD is the release commit, as the build jobs already do.
- `TestRealLinuxPackagesPass` builds a `.deb` and a `.pkg.tar.gz` byte for byte the way `linuxpkg.go` lays them out (GNU tar headers, `./` names in the `.deb`, gzip members, the `usr/bin` link, `.PKGINFO` and `.MTREE`) and a `.zsync` with nsgo's header, and requires all three to pass. The release workflow runs on pull requests that touch it, so the scan also runs over the packages nsgo really builds there.

## Alternatives considered

- **Refusing links with an absolute target, keeping relative ones**: the `usr/bin` link is absolute by design, since dpkg and pacman install it at the filesystem root; because links are never created, an absolute target cannot reach anything during the scan.
- **Unpacking `.dmg` (UDIF/HFS+), the Go installer's payload and the AppImage's squashfs**: each needs a reader the standard library lacks, a new dependency for a check whose input already exists unpacked on the same runner.
- **Applying the personal path rule to binaries**: third-party libraries bundled into the app, such as Sparkle and WinSparkle, can carry the source paths of their own builds, which would fail a release on paths that are not anyone's private data.

## Consequences

- The four Linux packages, both `.zsync` files and the macOS and Windows contents are scanned on every release; #1951's acceptance (real packages pass the scan) is checked by the release workflow's own runs.
- A home path compiled into a binary is still not caught; only text files and link targets are checked for one.
- If nsgo build changes its package directory naming, the editor job fails on the glob rather than scanning nothing.
