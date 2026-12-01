//go:build !release

package tilemap_test

import (
	"image"
	"testing"

	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/game/pkg/tilemap"
	"github.com/nsgo-dev/nsgo/core"
)

func TestDrawLayerCounterCountsPlainAtlasRun(t *testing.T) {
	ts := tilemap.NewGridTileset(1, core.ImageSource{URI: "asset:tiles.png"}, 16, 16, 4, 4)
	m := tilemap.New(4, 1, 16, 16, ts)
	m.SetAtlasBatching(true)
	m.Layers = []tilemap.TileLayer{tilemap.NewTileLayer("ground", 4, 1, []uint32{1, 2, 3, 4})}
	counter := &sprite.DrawCounter{}
	m.Stats = counter
	var d core.Drawing
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.AtlasCalls != 1 || counter.AtlasSprites != 4 || counter.SingleCalls != 0 || counter.LayerCalls != 0 || len(counter.Reasons) != 0 {
		t.Fatalf("plain layer stats = %+v, want one atlas run of 4", counter)
	}
}

func TestDrawLayerCounterCountsAtlasRunsAndBreakReasons(t *testing.T) {
	first := tilemap.NewGridTileset(1, core.ImageSource{URI: "asset:first.png"}, 16, 16, 4, 4)
	second := tilemap.NewGridTileset(9, core.ImageSource{URI: "asset:second.png"}, 16, 16, 4, 4)
	m := tilemap.New(7, 1, 16, 16, first, second)
	m.SetAtlasBatching(true)
	m.Layers = []tilemap.TileLayer{tilemap.NewTileLayer("mixed", 7, 1, []uint32{
		1, 2, tilemap.FlipHorizontal | 1, 3, 9, 10, 4,
	})}
	counter := &sprite.DrawCounter{}
	m.Stats = counter
	var d core.Drawing
	m.DrawLayer(&d, &m.Layers[0], nil)

	if counter.AtlasCalls != 2 || counter.AtlasSprites != 4 || counter.SingleCalls != 3 || counter.LayerCalls != 0 {
		t.Fatalf("mixed layer stats = %+v, want 2 atlas runs, 4 atlas tiles, 3 singles", counter)
	}
	if counter.Reasons["mirror"] != 1 || counter.Reasons["imageChange"] != 2 || counter.Reasons["lone"] != 2 {
		t.Fatalf("mixed layer reasons = %v, want mirror 1, imageChange 2, lone 2", counter.Reasons)
	}
	if calls, items, batches := counter.Totals(); calls != 5 || items != 7 || batches != 2 {
		t.Fatalf("Totals() = (%d, %d, %d), want (5, 7, 2)", calls, items, batches)
	}
}

func TestDrawLayerCounterCountsPlacedTilesWithoutBatching(t *testing.T) {
	ts := tilemap.NewGridTileset(1, core.ImageSource{URI: "asset:tiles.png"}, 16, 16, 4, 4)
	m := tilemap.New(2, 1, 16, 16, ts)
	m.Layers = []tilemap.TileLayer{tilemap.NewTileLayer("ground", 2, 1, []uint32{1, tilemap.FlipHorizontal | 1})}
	counter := &sprite.DrawCounter{}
	m.Stats = counter
	var d core.Drawing
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.AtlasCalls != 0 || counter.SingleCalls != 2 || counter.Reasons["lone"] != 1 || counter.Reasons["mirror"] != 1 {
		t.Fatalf("unbatched layer stats = %+v, want two singles with lone and mirror", counter)
	}

	m.Layers[0].TintColor = core.RGB(0x80ff80)
	m.Layers[0].Tinted = true
	counter.Reset()
	d.Ops = d.Ops[:0]
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.SingleCalls != 2 || counter.Reasons["tint"] != 2 {
		t.Fatalf("tinted layer stats = %+v, want two tint singles", counter)
	}
}

func TestDrawLayerCounterCountsYSortedTiles(t *testing.T) {
	ts := tilemap.NewGridTileset(1, core.ImageSource{URI: "asset:tiles.png"}, 16, 16, 4, 4)
	m := tilemap.New(4, 4, 16, 16, ts)
	layer := tilemap.NewTileLayer("trees", 4, 4, nil)
	layer.YSort = true
	m.Layers = append(m.Layers, layer)
	m.SetTile(0, 1, 1, 1)
	m.SetTile(0, 1, 2, 2)
	counter := &sprite.DrawCounter{}
	m.Stats = counter
	var d core.Drawing
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.AtlasCalls != 1 || counter.AtlasSprites != 2 || counter.SingleCalls != 0 {
		t.Fatalf("Y-sorted stats = %+v, want one atlas run of 2", counter)
	}

	m.SetTile(0, 1, 2, tilemap.FlipHorizontal|2)
	counter.Reset()
	d.Ops = d.Ops[:0]
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.AtlasCalls != 0 || counter.SingleCalls != 2 || counter.Reasons["mirror"] != 1 || counter.Reasons["lone"] != 1 {
		t.Fatalf("Y-sorted flipped stats = %+v, want singles mirror 1 and lone 1", counter)
	}
}

func TestDrawLayerCounterCountsCachedLayer(t *testing.T) {
	sheet := image.NewRGBA(image.Rect(0, 0, 32, 16))
	ts := tilemap.NewGridTileset(1, core.ImageSource{URI: "asset:sheet.png"}, 16, 16, 2, 2)
	m := tilemap.New(2, 1, 16, 16, ts)
	m.Layers = []tilemap.TileLayer{tilemap.NewTileLayer("static", 2, 1, []uint32{1, 2})}
	if _, _, err := m.CacheStaticLayer(0, map[string]image.Image{"asset:sheet.png": sheet}); err != nil {
		t.Fatalf("CacheStaticLayer: %v", err)
	}
	counter := &sprite.DrawCounter{}
	m.Stats = counter
	var d core.Drawing
	m.DrawLayer(&d, &m.Layers[0], nil)
	if counter.LayerCalls != 1 || counter.AtlasCalls != 0 || counter.SingleCalls != 0 {
		t.Fatalf("cached layer stats = %+v, want one layer call", counter)
	}
}
