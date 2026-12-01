//go:build !release

package scene_test

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/scene"
	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/game/pkg/tilemap"
	"github.com/nsgo-dev/nsgo/core"
)

func TestSceneStatsCountsTilemapAndBatchSubmissions(t *testing.T) {
	tm := testTilemap()
	tm.SetAtlasBatching(true)
	tm.Stats = nil
	hero := sprite.NewSprite(testAtlas.Frames["hero"])
	hero.X, hero.Y = 20, 20
	batch := &sprite.Batch{Atlas: testAtlas, Sprites: []*sprite.Sprite{&hero}}
	world := scene.NewLayer("world", scene.SpaceWorld, 0)
	world.AddTilemap(tm)
	world.AddBatch(batch)
	sc := scene.NewScene(nil)
	sc.AddLayer(world)
	counter := &sprite.DrawCounter{}
	sc.Stats = counter

	var d core.Drawing
	sc.Draw(&d)
	if counter.AtlasCalls != 1 || counter.AtlasSprites != 2 || counter.SingleCalls != 1 || counter.LayerCalls != 0 {
		t.Fatalf("scene stats = %+v, want the tilemap run of 2 plus the batch's lone sprite", counter)
	}
	if counter.Reasons["lone"] != 1 {
		t.Fatalf("scene reasons = %v, want lone 1", counter.Reasons)
	}
	if tm.Stats != nil || batch.Stats != nil {
		t.Fatal("scene draw left its counter attached to the layer's tilemap or batch")
	}
}

func TestSceneStatsLeavesItemCountersInPlace(t *testing.T) {
	tm := testTilemap()
	tm.SetAtlasBatching(true)
	tmCounter := &sprite.DrawCounter{}
	tm.Stats = tmCounter
	hero := sprite.NewSprite(testAtlas.Frames["hero"])
	hero.X, hero.Y = 20, 20
	batch := &sprite.Batch{Atlas: testAtlas, Sprites: []*sprite.Sprite{&hero}}
	world := scene.NewLayer("world", scene.SpaceWorld, 0)
	world.AddTilemap(tm)
	world.AddBatch(batch)
	sc := scene.NewScene(nil)
	sc.AddLayer(world)
	sceneCounter := &sprite.DrawCounter{}
	sc.Stats = sceneCounter

	var d core.Drawing
	sc.Draw(&d)
	if tmCounter.AtlasCalls != 1 || tmCounter.AtlasSprites != 2 {
		t.Fatalf("tilemap's own counter = %+v, want its run of 2", tmCounter)
	}
	if sceneCounter.AtlasCalls != 0 || sceneCounter.SingleCalls != 1 {
		t.Fatalf("scene counter = %+v, want only the batch's lone sprite", sceneCounter)
	}
	if tm.Stats != tmCounter || batch.Stats != nil {
		t.Fatal("scene draw did not restore the tilemap's own counter")
	}
}

func TestSceneStatsCountsSortedSpritesIndividually(t *testing.T) {
	hero := sprite.NewSprite(testAtlas.Frames["hero"])
	hero.X, hero.Y = 20, 20
	coin := sprite.NewSprite(testAtlas.Frames["coin"])
	coin.X, coin.Y = 30, 20
	batch := &sprite.Batch{Atlas: testAtlas, Sprites: []*sprite.Sprite{&hero, &coin}}
	world := scene.NewLayer("world", scene.SpaceWorld, 0)
	world.DepthSort = scene.SortY
	world.AddBatch(batch)
	sc := scene.NewScene(nil)
	sc.AddLayer(world)
	counter := &sprite.DrawCounter{}
	sc.Stats = counter

	var d core.Drawing
	sc.Draw(&d)
	if counter.AtlasCalls != 0 || counter.SingleCalls != 2 || counter.Reasons["lone"] != 2 {
		t.Fatalf("sorted sprite stats = %+v, want two lone singles", counter)
	}
}

func TestSceneStatsCountsYsortedTiles(t *testing.T) {
	tm := tilemap.New(2, 1, 16, 16, nil)
	ts := &tilemap.Tileset{
		Name:       "tiles",
		Image:      core.ImageSource{URI: "asset:tiles.png"},
		FirstGID:   1,
		TileWidth:  16,
		TileHeight: 16,
		Columns:    2,
		TileCount:  2,
	}
	layer := tilemap.NewTileLayer("trees", 2, 1, []uint32{1, 2})
	layer.YSort = true
	tm.Tilesets = []*tilemap.Tileset{ts}
	tm.Layers = []tilemap.TileLayer{layer}
	tm.Stats = nil
	world := scene.NewLayer("world", scene.SpaceWorld, 0)
	world.DepthSort = scene.SortY
	world.AddTileLayer(tm, &tm.Layers[0])
	sc := scene.NewScene(nil)
	sc.AddLayer(world)
	counter := &sprite.DrawCounter{}
	sc.Stats = counter

	var d core.Drawing
	sc.Draw(&d)
	if counter.AtlasCalls != 1 || counter.AtlasSprites != 2 || counter.SingleCalls != 0 {
		t.Fatalf("Y-sorted scene stats = %+v, want one atlas run of 2", counter)
	}
}
