# Agent Note: Runnable package examples

Status: implemented

## Problem

The package guide claimed every library package had a runnable example, but many packages had no `Example` function and the documented online package paths were stale. New packages could be added without a check enforcing discoverability.

## Decision

Add examples for the packages identified by #1559, using deterministic output for offline packages and compile-only examples for storage or tooling packages whose primary path needs an external service or command context. Add a repocheck test that pins the required package set to at least one `Example` function. Update the bilingual package guide to use current `online/accounts` paths and describe examples as entry-point coverage.

## Alternatives considered

Adding elaborate gameplay examples to every package would make the docs expensive to maintain and couple examples to unstable APIs. Empty example functions would satisfy discovery but teach nothing, so offline packages print a stable exported value while external-service packages remain compile-only.

## Consequences

A package added to the required list needs an example before its documentation check passes. Example output must remain deterministic, and storage/tooling examples may compile without running when their dependencies are unavailable.
