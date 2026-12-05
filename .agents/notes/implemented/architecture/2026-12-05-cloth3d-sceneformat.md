# Cloth3D scene contract

Issue #3268 adds a strict `cloth3d` component schema mirroring `physics3d.ClothConfig`. Fields are scalar YAML values so files remain reviewable and deterministic; unknown fields are rejected by the component registry.
