# Agent Note: account data export

Status: implemented

## Problem

Players had no endpoint to obtain a portable copy of their account profile and linked identities, or to remove their account and sessions from the account service.

## Decision

Add `Service.DataExport` and authenticated `GET /v1/me/export`, plus `Service.DeleteAccount` and `DELETE /v1/me`. Stores remove the account, identities and sessions atomically where their backend supports cascades. The JSON document contains account metadata and provider identities while excluding password hashes, session secrets and tokens.

## Consequences

Clients can present self-service export and account deletion actions without exposing credentials. Cloud-save and leaderboard erasure fan-out remains a deployment integration boundary until their account-wide eraser contracts land.

## Alternatives considered

Returning the internal account record was rejected because it would couple the wire format to storage fields and risk exposing secrets. A server-side archive was rejected because clients need an immediate portable JSON document.
