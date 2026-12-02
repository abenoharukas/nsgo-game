# Agent Note: Core asset retry classification avoids the platform net dependency

Status: implemented

## Problem

The core `pkg/assets` retry classifier imported `net/url` only to special-case `url.Error`. On Windows, the standard library's `net/url` implementation brings `net` into the package dependency graph, so the repository's headless dependency check failed even though remote HTTP loading lives in `pkg/assets/remote`.

## Decision

The classifier relies on its existing structural `net.Error` detection and the early `context.Canceled` check. Those cover transport URL errors and cancellation without importing `net/url` from the core package.

## Alternatives considered

- **Allow `net` in the dependency check**: this would hide a platform-specific dependency in a package whose contract excludes networking.
- **Keep a reflective `url.Error` check**: this would preserve a special case at the cost of type-name reflection and an opaque dependency contract.

## Consequences

Windows core-asset builds no longer pull `net` through `net/url`, while transport errors that implement `net.Error` retain offline classification and cancellation remains non-retryable. The classifier has no direct dependency on the URL package.
