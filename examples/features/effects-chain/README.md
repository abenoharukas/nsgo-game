# Effects chain feature example

This feature sample demonstrates composing `effects.Chain` stages over a frame and using its CPU `Reference` path in tests. It is intentionally asset-free so it can be built in desktop and web smoke jobs.

```go
chain := effects.Chain{effects.Vignette{Radius: 0.8}, effects.Flash{Amount: 0.2}}
frame := chain.Reference(input)
```
