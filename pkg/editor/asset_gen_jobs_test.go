package editor

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/tooling/genjob"
)

func TestAssetGenLegacyRequestCarriesStableRequestID(t *testing.T) {
	ed, _ := newAssetGenTestProject(t)
	defer ed.DisconnectAllAssetGenerators()
	transport, calls, mu := startFixtureImageGenerator(t, "fake", true, nil)
	if err := ed.ConnectAssetGenerator(context.Background(), GeneratorServerConfig{Name: "fake", Kind: AssetGenImages}, transport); err != nil {
		t.Fatal(err)
	}
	if _, err := ed.GenerateAsset(context.Background(), GenerateAssetParams{TargetPath: "art/a.png", Generator: "fake", Prompt: "a"}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(*calls) != 1 {
		t.Fatalf("calls=%d", len(*calls))
	}
	if id, ok := (*calls)[0].args["request_id"].(string); !ok || len(id) < 8 || id[:4] != "gen-" {
		t.Fatalf("request_id=%v", (*calls)[0].args["request_id"])
	}
}

func TestCancelAssetGenerationMarksJobCancelled(t *testing.T) {
	root := t.TempDir()
	ed := &Editor{ProjectPath: filepath.Join(root, "game.yaml")}
	ed.assetGen.inFlightRequestID = "gen-cancel"
	job := &genjob.Job{Version: genjob.Version, RequestID: "gen-cancel", Generator: "fake", Tool: "generate_asset", Kind: "images", Target: "art/a.png", Fingerprint: strings.Repeat("a", 64), State: genjob.StateQueued, Phase: "queued"}
	b, err := genjob.Encode(job)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeAssetGenFile(filepath.Join(root, ".game", "generated", "gen-cancel", "job.yaml"), b); err != nil {
		t.Fatal(err)
	}
	ed.CancelAssetGeneration()
	b, err = os.ReadFile(filepath.Join(root, ".game", "generated", "gen-cancel", "job.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	job, err = genjob.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if job.State != genjob.StateCancelled {
		t.Fatalf("state=%s", job.State)
	}
}

func TestClosingAssetGeneratorLeavesGenerationRunning(t *testing.T) {
	ed := &Editor{}
	cancelled := false
	ed.assetGen.open = true
	ed.assetGen.busy = true
	ed.assetGen.inFlightCancel = func() { cancelled = true }
	ed.SetAssetGeneratorOpen(false)
	if cancelled {
		t.Fatal("closing Generated Assets cancelled the active generation")
	}
	if !ed.assetGen.busy {
		t.Fatal("closing Generated Assets cleared the active generation")
	}
}

func TestAssetGenJobPersistsAndRecoversCandidate(t *testing.T) {
	root := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	req := &AssetGenerationRequest{ID: "gen-test", TargetPath: "art/a.png", Kind: AssetGenImages, Generator: "fake", Prompt: "a", RemoteTask: "provider-task-7", Candidates: []GeneratedCandidate{{ID: "A", MimeType: "image/png", CleanBytes: data.Bytes()}}}
	if err := persistAssetGenJob(root, req, genjob.StateCompleted, "downloaded", ""); err != nil {
		t.Fatal(err)
	}
	jobData, err := os.ReadFile(filepath.Join(assetGenJobDir(root, req.ID), "job.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	job, err := genjob.Parse(jobData)
	if err != nil || len(job.Candidates) != 1 {
		t.Fatalf("job = %#v, err=%v", job, err)
	}
	if job.RemoteTask != req.RemoteTask {
		t.Fatalf("remote task = %q, want %q", job.RemoteTask, req.RemoteTask)
	}
	loaded, ok := (&Editor{}).assetGenRequestFromJob(root, job)
	if !ok || len(loaded.Candidates) != 1 || loaded.Candidates[0].ID != "A" {
		t.Fatalf("loaded = %#v, ok=%v", loaded, ok)
	}
	if loaded.RemoteTask != req.RemoteTask {
		t.Fatalf("loaded remote task = %q, want %q", loaded.RemoteTask, req.RemoteTask)
	}
	if err := os.WriteFile(filepath.Join(assetGenJobDir(root, req.ID), job.Candidates[0].FileName), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := (&Editor{}).assetGenRequestFromJob(root, job); ok {
		t.Fatal("changed candidate bytes were accepted")
	}
}

func TestAssetGenJobMarksInterruptedRunFailed(t *testing.T) {
	root := t.TempDir()
	job := &genjob.Job{Version: genjob.Version, RequestID: "gen-running", Generator: "fake", Tool: "generate_asset", Kind: "images", Target: "art/a.png", Fingerprint: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", State: genjob.StateRunning, Phase: "generating"}
	data, err := genjob.Encode(job)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeAssetGenFile(filepath.Join(assetGenJobDir(root, job.RequestID), "job.yaml"), data); err != nil {
		t.Fatal(err)
	}
	ed := &Editor{ProjectPath: filepath.Join(root, "game.yaml")}
	ed.loadAssetGenJobsForProject()
	updatedData, err := os.ReadFile(filepath.Join(assetGenJobDir(root, job.RequestID), "job.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	updated, err := genjob.Parse(updatedData)
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != genjob.StateFailed || updated.Phase != "interrupted" {
		t.Fatalf("updated job = %#v", updated)
	}
}
