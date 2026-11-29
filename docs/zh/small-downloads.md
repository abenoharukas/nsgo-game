# 更小的下载包与更快的首屏

更快的首帧取决于首个安装包必须包含什么。保持首组资源小，在游戏可操作后再加载其余内容，并用同一组预算文件测量每次发布。本页把资源、Web 与包体积指南串在一起。

## 只把首屏数据放进模块

通过 `//go:embed` 嵌入的文件会成为 Go 模块的一部分。在 Web 上，它们会在首帧前随模块一起下载，解码后的数据会在整个会话中留在内存里。可以把需要在 `resources/` 可用前显示的启动画面、字体或少量 UI 精灵嵌入模块。

运行时内容应放在 `resources/`。`asset:` URI 通过 `core.Scope.ReadAsset` 读取，`assets.Manager` 按命名资源组加载，并且不会阻塞引擎 goroutine。同一个 URI 可在桌面、移动端和 Web 上使用；在 Web 上，浏览器只会在资源组需要时获取文件。资源管理器与资源组 API 见[资源](assets.md)。

```go
mgr := assets.NewManager(cx)
boot := mgr.Group("boot").
	AddImage("title", core.Src("asset:ui/title.png")).
	AddSound("confirm", audio.Source{URI: "asset:ui/confirm.m4a"})
level := mgr.Group("level-1").
	AddAtlas("hero", "asset:hero/hero.json", core.Src("asset:hero/hero.png")).
	AddCustom("map", "asset:levels/level-1.yaml", loadLevel, nil)
```

不要为了省事把完整的资源目录嵌入模块。这样每张图片、每个声音和每个关卡都会成为首启字节，即使玩家永远不会进入对应内容。

## 让首组资源尽快可见

用 `assets.LoadingScreen` 包住首组资源。它会开始加载，提供响应式进度条，并且只有全部项目成功后才调用 `OnReady`。首组只放标题画面、输入提示、该画面使用的字体以及第一个可玩的场景。

```go
return assets.LoadingScreen{
	Group:  boot,
	OnReady: func() { showTitle = true },
	View: func(progress float64, err error) core.Node {
		return core.Text{Content: fmt.Sprintf("Loading %.0f%%", progress*100)}
	},
}
```

首帧显示后，可以在菜单或上一关卡中调用 `level.Load`。如果场景切换必须等待，就显示同一个进度 signal。场景结束后释放资源组，让已解码的图片、声音和自定义值能够被回收。

在启动时注册可选资源组不会读取文件，因此游戏可以先描述所有场景，只在进入某个场景时获取该组。

## 将大内容移出基础包

当内容应在安装后再下载时，使用签名 DLC 包。`game assets` 生成编码后的 `resources/` 文件，`game dlc` 写出确定性的 ZIP 与清单。运行时 `assets.NewDLCManager` 会在把资源包挂载到资源组前校验大小、SHA-256 与 Ed25519 签名。`PackCache` 可以续传中断的下载；已有校验通过的包即使没有网络也能直接使用。公钥放进游戏，签名私钥放在 CI 机密存储中。[资源的 DLC 小节](assets.md)说明清单与限制。

如果 CDN 提供的是单个文件集合，可以在 `game.yaml` 中配置 `assets.remote`。资源构建会写出带内容哈希的路径和带版本的 `remote.yaml` 清单。远程缓存会在保存前校验每个响应，缓存的资源组也能在离线时使用。

在 iOS 与 Android 上，可在 `nsgo.yaml` 中用 `mobile.exclude_resources` 排除只用于桌面的文件。这只影响移动端包，桌面与 Web 构建仍可使用这些资源。

## 让 Web 启动可重复

对于首次联网启动后还应可用的 Web 发布包，在 `nsgo.yaml` 中设置 `web.offline: true`。NSGo 会写出缓存发布包及其资源的 service worker。通过 HTTPS 提供结果，或使用 `go tool nsgo build -target web -run` 做本地预览。首次启动仍需下载模块与首组资源，因此离线缓存不能代替缩小首组。

`nsgo build` 会写出 WebAssembly 的 Brotli 与 gzip 副本。服务器应设置 `Content-Type: application/wasm`、匹配的 `Content-Encoding` 以及 `Vary: Accept-Encoding`；[Web 发布小节](shipping.md#web)列出了服务器示例。嵌入游戏的 iframe 使用 `allow="autoplay; fullscreen; gamepad"`；游戏使用指针锁定时再加入 `allow-pointer-lock`。

## 选择紧凑的资源编码

- 把音乐和较长的音效转换为 AAC（`.m4a`）或 MP3，并为内容选择合适的码率。需要循环点或精确低延迟播放的短音效保留 WAV。
- 用 `game assets` 将纹理编码为 KTX2，并把精灵打包成图集。mipmap 与更高分辨率变体会增加字节，只在目标平台确实需要时添加。
- 只烘焙字体需要的字形。`chars` 或 `charsFrom` 字符串表可以让位图字体小于完整 Unicode 图集。
- 将关卡数据、对话和其他文本放入 `resources/`，随着场景组加载，不要让它们进入模块。

音频 `format`、`rate`、`channels` 与 `bitrate` 选项位于 `game.yaml` 的 `assets.audio` 目标或资源旁的 `.import.yaml` 边车文件中。边车文件会覆盖单个文件的目标设置。见[项目资源](project.md#资源)和[导入设置旁注文件](formats.md#导入设置旁注文件)。

## 测量结果

从游戏模块或仓库根目录运行体积检查。wasm 预算默认使用相对于当前工作目录的 `benchmarks/web-budget.json`。`-budget-mb` 只替换 wasm 原始字节上限；AAB、APK 与 IPA 只替换归档总大小上限，Android 的每 ABI 上限由 `-abi-budget-mb` 替换。

```sh
go run github.com/nsgo-dev/game/cmd/game size -kind wasm -budget benchmarks/web-budget.json -wasm dist/game.wasm
go run github.com/nsgo-dev/game/cmd/game size -kind aab release/game.aab
go run github.com/nsgo-dev/game/cmd/game size -kind ipa release/game.ipa
```

CI 的预算任务运行在 Depot runner `depot-ubuntu-24.04-4` 与 `depot-macos-15` 上。完整的 flag 表、分类上限与报告格式见[包体积预算](package-size-budgets.md)。

发布时可以按以下顺序执行：

1. 加载首组资源并显示 `LoadingScreen`。
2. 进入标题画面，同时在后台加载第一个关卡组。
3. 只有玩家需要时才挂载后续关卡或 DLC。
4. 主机支持 HTTPS 时，用离线缓存构建 Web 包。
5. 为每个包运行 `game size`，并将报告与发布产物一起保存。
