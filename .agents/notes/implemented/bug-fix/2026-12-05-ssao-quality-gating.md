# SSAO quality gating follows effects budget

The scene environment quality filter now keeps SSAO tied to the preset's general `Effects` budget, independently of the optional SSR override. A quality preset can disable reflections without unexpectedly disabling ambient occlusion, while low quality still disables both as part of its effects reduction.

The regression test covers an effects-enabled preset with `SSR: false` and the low preset. This keeps the two controls intentional and prevents future refactors from coupling unrelated post effects.
