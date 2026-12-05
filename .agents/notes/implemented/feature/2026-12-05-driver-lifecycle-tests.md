---
title: "Driver clips restore undriven values"
date: 2026-12-05
---

## Context

Driver tracks temporarily override numeric scene channels. A non-hold clip must not leave a stale value after its end, and Reset must restore the initial pose.

## Decision

Add a regression test that seeks through an active driver clip, seeks after its window, and resets the timeline, asserting the original scene value is restored at both boundaries.

## Rejected alternatives

No runtime change is needed because per-frame snapshots already provide restoration; adding coverage avoids duplicating that logic.
