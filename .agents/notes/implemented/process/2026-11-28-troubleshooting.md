# Agent Note: First-run troubleshooting documentation

Status: implemented

## Problem

The documentation explained file-loader errors but did not collect the setup, platform, release, browser-audio and log-location failures newcomers encounter before a game starts.

## Decision

Add mirrored English and Chinese troubleshooting pages with exact error fragments, causes and fixes. Link them from getting started, the tutorial, the documentation overview and the website sidebar. Keep file-loader guidance in `errors.md`, whose title makes that scope explicit. Add target-specific log and crash guidance to the `gamedebug` pages and point it to NSGo's running-and-debugging documentation.

## Alternatives considered

- Add isolated notes to each command page. That leaves users searching several pages for one first-run failure and does not provide a stable exact-message index.
- Rename `errors.md`. Its loader-focused title and API explanation remain useful, so the troubleshooting page links to it instead.

## Consequences

New users have one searchable path for setup and runtime failures in both languages, and the package guide explains where output goes after the game starts. Exact messages may evolve with upstream NSGo tooling, so future command changes should update this page alongside the affected guide.
