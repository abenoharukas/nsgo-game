# Agent Note: deterministic battle formulas

Status: implemented

## Problem

Battle actions had one fixed damage expression and could not represent deterministic authored formulas without changing the runner's numeric rules.

## Decision

`Action.Formula` and `EvaluateFormula` add a deliberately small arithmetic language for battle damage. It supports numeric literals, attacker/defender attack and defense values, four arithmetic operators, unary minus, and parentheses. A valid formula supplies the complete base damage before the minimum-one rule, while actions without one retain the existing `Power + Attack - Defense` rule.

The evaluator is pure and deterministic. Invalid formulas return errors from `EvaluateFormula`; battle callers can validate formulas when loading rpgdata or authoring skills before creating actions.

## Alternatives considered

Using an embedded general-purpose expression engine would expand the accepted language and weaken deterministic validation. A small parser keeps the vocabulary explicit and stable.

## Consequences

Formula authors gain deterministic damage customization. The parser adds a validation surface that callers must check before constructing actions.
