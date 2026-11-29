package editor

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/game/pkg/tooling/genjob"
)

func TestAssetGenJobPersistsAndRecoversCandidate(t *testing.T) {
	root := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	req := &AssetGenerationRequest{ID: "gen-test", TargetPath: "art/a.png", Kind: AssetGenImages, Generator: "fake", Prompt: "a", Candidates: []GeneratedCandidate{{ID: "A", MimeType: "image/png", CleanBytes: data.Bytes()}}}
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
	loaded, ok := (&Editor{}).assetGenRequestFromJob(root, job)
	if !ok || len(loaded.Candidates) != 1 || loaded.Candidates[0].ID != "A" {
		t.Fatalf("loaded = %#v, ok=%v", loaded, ok)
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
