# Agent note: deterministic battle formulas

Status: implemented

`Action.Formula` and `EvaluateFormula` add a deliberately small arithmetic language for battle damage. It supports numeric literals, attacker/defender attack and defense values, four arithmetic operators, unary minus, and parentheses. A valid formula supplies the complete base damage before the minimum-one rule, while actions without one retain the existing `Power + Attack - Defense` rule.

The evaluator is pure and deterministic. Invalid formulas return errors from `EvaluateFormula`; battle callers can validate formulas when loading rpgdata or authoring skills before creating actions.
