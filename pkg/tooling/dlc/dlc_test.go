package dlc

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildIsDeterministicAndVerifies(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "levels", "forest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "levels", "forest", "map.txt"), []byte("map"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.psd"), []byte("omit"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Definition{Version: 1, ID: "forest", PackVersion: "1.2.0", Include: []string{"levels/forest/**", "**/*.psd"}, Exclude: []string{"**/*.psd"}}
	out := filepath.Join(t.TempDir(), "packs")
	first, err := Build(d, BuildOptions{Root: root, OutputDir: out, BaseURL: "https://cdn.example.test/packs", PrivateKey: private})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(first.PackPath)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Build(d, BuildOptions{Root: root, OutputDir: filepath.Join(t.TempDir(), "packs"), BaseURL: "https://cdn.example.test/packs", PrivateKey: private})
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(second.PackPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("same inputs produced different ZIP bytes")
	}
	if err := Verify(first.ManifestPath, private.Public().(ed25519.PublicKey)); err != nil {
		t.Fatal(err)
	}
}

func TestParseDefinitionRejectsUnknownFields(t *testing.T) {
	if _, err := ParseDefinition([]byte("version: 1\nid: x\npackVersion: 1\nunknown: true\n")); err == nil {
		t.Fatal("unknown field accepted")
	}
}
