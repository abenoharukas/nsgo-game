# Agent note: eight-direction movement runtime

Status: implemented

The input behavior schema already described `eight_direction` but had no reusable runtime step. `StepEightDirection` now provides a pure fixed-step transition over a small `EightDirectionState`. It normalizes and quantizes the input vector, accelerates toward the configured maximum speed, and decelerates toward rest when input is released. The function validates finite inputs and the schema's four/eight direction constraint so malformed authored settings fail before movement runs.

The API does not own input bindings, scene mutation, or persistence. A game or `BuiltScene` integration can provide those policies while using the same deterministic transition in tests and playback.
