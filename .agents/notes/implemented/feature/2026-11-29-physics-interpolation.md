# Fixed-step physics interpolation

Status: implemented

Rigid bodies and tilemap cameras retain their previous fixed-step pose and expose deterministic interpolation and reset methods. Rendering callers can interpolate without mutating simulation state.
