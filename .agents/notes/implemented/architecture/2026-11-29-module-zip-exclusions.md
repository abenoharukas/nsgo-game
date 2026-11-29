# Agent Note: Root module zip exclusions

Status: implemented

## Problem

Website and design assets lived below the root module and were therefore included in every root module zip downloaded by Go clients.

## Decision

`website` and `design` declare nested Go modules. The module boundary excludes their files from the root module's zip while preserving them in the repository.

## Alternatives considered

Moving the directories out of the repository would break the website and design workflows. A zip post-processing step cannot affect the module proxy's canonical zip.

## Consequences

Root module downloads omit website and design trees. Tools that intentionally work inside those directories must address their nested module explicitly.
