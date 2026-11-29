
### 玩家主机端口映射

`pkg/online/portmap` 提供网关端口映射的请求和映射契约。原生 UPnP、NAT-PMP 或 PCP 提供者可以通过 `portmap.SetProvider` 安装；`Open` 返回 `ErrNoGateway`、`ErrRefused`、`ErrDoubleNAT` 或 `ErrUnsupported` 时，调用方应回退到 `RelayTransport`。
