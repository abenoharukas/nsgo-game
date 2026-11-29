# Agent Note: Template residue audit coverage

Status: implemented

## Problem

The merged template residue checker already compared rule/data bytes, project name and window title, README and credits, and respected `origin.keep`, but its tests did not explicitly lock down every category or the distinction between source-only origins and a mismatched recorded path.

## Decision

Extend the focused `check_template` tests to assert that `keep: [name]` suppresses both name and title residue while leaving file and documentation warnings, that a source-only template origin resolves when all categories are kept, and that a path that does not name the source template does not fall back to the source module. Update the template guides to enumerate the compared fields.

## Alternatives considered

Changing residue matching without a failing case would risk altering the established path-first contract. Adding a second checker would duplicate the existing warning path and make `game check` report inconsistent origins.

## Consequences

Future changes to `originTemplate`, category filters or warning fields must preserve the complete acceptance matrix. The warnings remain advisory and continue to leave `game check` successful.

## Verification

`go tool nsgo test ./internal/gamecli -- -run 'TestTemplateResidue'` and `go tool nsgo check ./internal/gamecli` pass.
