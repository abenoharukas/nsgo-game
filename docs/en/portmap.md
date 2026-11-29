# portmap

`game/pkg/online/portmap` is the stable contract for player-hosted gateway mappings. `Request` validates the transport protocol, internal port, and lease lifetime. Providers return a `Mapping` with an external address, renewal, and close operations. The default provider reports `ErrUnsupported` until a platform provider is installed.
