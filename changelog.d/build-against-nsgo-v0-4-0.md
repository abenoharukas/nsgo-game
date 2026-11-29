### Changed

- The game layer, every project template and the sample games build against NSGo v0.4.0, whose recorded draw operations carry images and atlas sprites by index into the drawing's own buffers and whose `Font` carries variable-font axes and features; inside a project whose tools declare the game layer's `cmd/game`, `nsgo game` now runs the module's own tool on NSGo v0.4.0 or later (#8).
