# CSG polygon holes validation

`sceneformat` now carries polygon hole outlines and validates them through `internal/csgpoly`, keeping scene parsing rules aligned with the CSG builder. Geometry generation remains a follow-up because the public CSG polygon type must gain hole-aware triangulation and wall generation together.
