package editor

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentDefinitionsRoundTripAndStrictDecode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agents.yaml")
	agents := []AgentDefinition{
		{ID: "zeta", Label: "Zeta", Binary: "zeta", Adapter: AgentAdapterACP},
		{ID: "alpha", Label: "Alpha", Binary: "alpha", Adapter: AgentAdapterACP, ACPFallbacks: [][]string{{"--legacy"}}},
	}
	if err := SaveAgentDefinitions(path, agents); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := LoadAgentDefinitions(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveAgentDefinitions(path, got); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(path)
	if !bytes.Equal(first, second) {
		t.Fatalf("round trip changed file:\n%s\n%s", first, second)
	}
	if _, err := LoadAgentDefinitions(writeAgentTable(t, "version: 1\nagents:\n  - id: x\n    label: X\n    bin: x\n    adapter: acp\n    unknown: true\n")); err == nil {
		t.Fatal("unknown field accepted")
	}
	if _, err := LoadAgentDefinitions(writeAgentTable(t, "agents: []\n")); err == nil {
		t.Fatal("missing version accepted")
	}
}

func writeAgentTable(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agents.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
