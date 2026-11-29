# Agent Note: Accounts identity verifier boundary

Status: implemented

## Problem

The accounts service accepted provider callbacks but supplied no safe verifier for signed OIDC or Apple identity tokens. Steam and mini-program exchanges also need each game's private credentials and provider SDK contract.

## Decision

`accounts/identity` verifies OIDC and Apple JWTs with issuer, audience, time and JWKS signature checks. It wraps Steam and mini-program server-side exchange callbacks and redacts callback errors before they reach callers. Game Center and Play Games remain explicit integration boundaries until NSGo exposes the signed credentials named by the issue dependency.

## Alternatives considered

- Keep every provider as an application callback. That leaves JWT signature and claim validation duplicated in each service, so OIDC and Apple receive a shared verifier.
- Add provider SDK credentials to the accounts YAML. Secrets and provider-specific exchange contracts differ per deployment, so callbacks remain the boundary for Steam and mini-programs.

## Consequences

Services can verify OIDC and Apple tokens without sharing provider code, while provider exchange credentials stay outside project files. Unknown key IDs refresh the JWKS cache. Game Center and Play Games require a later NSGo integration step.
