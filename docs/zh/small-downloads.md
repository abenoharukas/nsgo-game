# 更小的下载与更快的启动

首帧只加载它需要的内容。将运行时文件放在 `resources/` 中，并用 `asset:` URI 引用。它们不会进入 Go 二进制，Web 目标可以按需获取。对于加载资源系统前必须可用的小文件（例如加载画面图片或很小的启动表），使用 `//go:embed` 或 `assets.WithFS`。

## 加载首个小资源组

创建 `assets.Manager`，为首个场景登记资源组，并在加载期间挂载 `assets.LoadingScreen`。首帧显示后再从首个场景启动其他资源组，避免它们的字节数拖慢初始画面。

```go
mgr := assets.NewManager(cx)
first := mgr.Group("first").AddImage("logo", core.Src("asset:ui/logo.png"))
later := mgr.Group("level").AddAtlas("hero", "asset:hero.json", core.Src("asset:hero.png"))
return assets.LoadingScreen{Group: first, View: loadingView, Next: func() core.Node {
		later.Load(nil)
		return gameView(mgr)
}}
```

`resources/` 文件会随发布包一起提供。可以用 `mobile.exclude_resources` 从 iOS 和 Android 包中排除仅桌面使用的资源组。可选内容应制作 DLC，并用 `go tool game dlc verify` 校验，不要把所有关卡塞进首次下载。

## Web 缓存与进度

当发布版本应在首次成功启动后缓存资源时，在 `nsgo.yaml` 中设置 `web.offline`。Web 加载器通过 `assets.Group.Progress` 信号报告进度，`LoadingScreen` 也使用同一信号；可用 `LoadingScreen.View` 或 `LoadingView` 替换默认界面。`nsgo build` 会写出 WebAssembly 的 Brotli 和 gzip 副本，供服务器按协商结果发送。

## 音频与预算

音乐和短音效优先使用压缩的 `.ogg`、`.m4a` 或 `.mp3`，避免 WAV。发布到商店前运行 `go tool game size -kind wasm -budget benchmarks/web-budget.json` 以及 AAB、IPA 预算检查。报告会列出最大文件和分类，便于定位首个资源组或新依赖带来的成本。

详见[资源](assets.md)、[构建与发布](shipping.md)和[包大小预算](package-size-budgets.md)。
