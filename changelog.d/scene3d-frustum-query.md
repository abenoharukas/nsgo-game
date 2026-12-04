### Changed

- Consolidate `scene3d.Scene` frustum queries by removing the duplicate `CullFrustum` and `QueryFrustumVolume` aliases. Use `QueryFrustum` for a view-projection matrix or `CullFrustumInto` for a prepared frustum and reusable output.
