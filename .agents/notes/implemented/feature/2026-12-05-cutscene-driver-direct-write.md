# Cutscene drivers write scene channels

Driver tracks evaluate expressions and now apply the resulting numeric value through the same channel path as animation tracks before invoking the observer callback. This keeps declarative drivers useful without requiring host glue and preserves 2D/3D synchronization through existing scene update hooks.

The implementation reuses `applyAnimNumeric` so blending and component channels remain consistent with animation tracks. A direct write test covers a dependent object channel.
