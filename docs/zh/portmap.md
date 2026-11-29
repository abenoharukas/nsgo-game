# portmap

`game/pkg/online/portmap` 是玩家主机网关映射的稳定契约。`Request` 校验传输协议、内部端口和租约时长。提供者返回带有外部地址、续租和关闭操作的 `Mapping`。在安装平台提供者前，默认提供者返回 `ErrUnsupported`。
