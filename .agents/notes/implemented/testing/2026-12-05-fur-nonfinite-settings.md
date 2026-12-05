# Agent Note: Fur non-finite settings regression coverage

Status: implemented

## Problem

Fur generation rejects non-finite strand settings, but the regression suite did not exercise every setting or all three non-finite float forms.

## Decision

Keep a table-driven test in `pkg/scenemodel/fur_test.go` that applies NaN, positive infinity, and negative infinity to each validated strand setting and requires generation to return an error.

## Consequences

Future changes to fur validation will fail close to the affected contract. The test adds no renderer dependency and uses a minimal finite triangle base.

## Alternatives considered

Testing only NaN was rejected because infinity values can follow different arithmetic paths. Testing each field in separate functions was rejected because the shared matrix is easier to audit and extend.

## Verification

`go tool nsgo test ./pkg/scenemodel` exercises the regression test.
