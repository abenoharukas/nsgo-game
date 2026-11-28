# Agent Note: Tutorial self-contained chapter guidance

Status: implemented

## Problem

Readers could not tell which tutorial snippets were complete files and which were excerpts, making the own-module workflow appear to require hidden declarations from repository examples.

## Decision

State explicitly that chapter 1 is self-contained and later chapters may abbreviate snippets while naming changed files and linking to finished chapter directories. Keep the existing tutorial project and CI examples as the canonical complete sources for later chapters.

## Alternatives considered

Duplicating every later chapter's complete files into each documentation page would create large maintenance copies. Starting the tutorial from a generated template would change the learning path and obscure the minimal module setup.

## Consequences

Readers have a clear copy-and-run contract while repository examples remain the single complete source for later chapters.

## Verification

The bilingual tutorial pages, changelog and testing note pass repository validation. Existing chapter example tests remain the compile check.
