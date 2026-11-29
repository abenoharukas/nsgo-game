# Agent Note: WeChat delivery contract

Status: implemented

## Problem

The WeChat goods-delivery handler verified the event signature and environment, but accepted malformed delivery identity and goods fields before passing them to the game's grant callback. The wire contract also had no versioned schema artifact for backend integrations.

## Decision

Validate the order number with the same bounded grammar used by signed orders, require an OpenID and product ID, require a positive quantity, and reject negative prices. Publish the required fields as a versioned JSON Schema while allowing platform extension fields for forward compatibility.

## Alternatives considered

- Rejecting every unknown JSON field would break when WeChat adds notification metadata already present in recorded payloads.
- Leaving validation to each game's Deliver callback would allow inconsistent trust boundaries and make malformed retries harder to diagnose.

## Consequences

Handlers refuse malformed payloads before any grant side effect. Existing signature, environment, and in-process idempotency behavior remains unchanged, and backend services can validate payloads against the checked-in schema.

## Verification

WeChat signature, tamper, environment, retry, concurrency, and malformed-delivery tests pass with the focused package test command.
