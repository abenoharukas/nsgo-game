
### Screen-reading distortion regions

`postfx.NewDistortion` stores bounded view-space `DistortRegion` values for shockwaves, heat haze, normal-map refraction, and mirror bands. `Set` copies and caps regions deterministically so a renderer can consume them without mutating simulation state.
