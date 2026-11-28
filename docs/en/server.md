
### Player-hosted port mapping

`pkg/online/portmap` provides the request and mapping contract for gateway port mapping. A native UPnP, NAT-PMP, or PCP provider can be installed with `portmap.SetProvider`; callers fall back to `RelayTransport` when `Open` returns `ErrNoGateway`, `ErrRefused`, `ErrDoubleNAT`, or `ErrUnsupported`.
