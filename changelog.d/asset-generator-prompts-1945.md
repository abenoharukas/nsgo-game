### Added

- `editor`: generator calls now send `ComposeAssetPrompt`'s composition of the person's prompt, the brief's style summary and a kind-specific framing suffix, recorded as `AssetGenerationRequest.ComposedPrompt`, while `.source.yaml` and Vary/Refine/Regenerate keep the person's own prompt; `AssetReferenceHash` returns the SHA-256 digest of reference bytes (#1945).
