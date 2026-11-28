package editor

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// AgentAdapter identifies the protocol a local agent speaks.
type AgentAdapter string

const (
	AgentAdapterACP    AgentAdapter = "acp"
	AgentAdapterClaude AgentAdapter = "claude"
	AgentAdapterCodex  AgentAdapter = "codex"
)

// AgentDefinition describes a local agent executable. Rows are user-level
// configuration and are never read from a project directory.
type AgentDefinition struct {
	ID           string       `yaml:"id"`
	Label        string       `yaml:"label"`
	Binary       string       `yaml:"bin"`
	Aliases      []string     `yaml:"aliases,omitempty"`
	Adapter      AgentAdapter `yaml:"adapter"`
	ACPArgs      []string     `yaml:"acp_args,omitempty"`
	ACPFallbacks [][]string   `yaml:"acp_fallbacks,omitempty"`
	LoginArgs    []string     `yaml:"login_args,omitempty"`
	ModelFlag    string       `yaml:"model_flag,omitempty"`
}

type agentTableFile struct {
	Version int               `yaml:"version"`
	Agents  []AgentDefinition `yaml:"agents"`
}

const agentTableVersion = 1

// BuiltinAgentDefinitions lists the native adapters and common ACP agents.
func BuiltinAgentDefinitions() []AgentDefinition {
	return []AgentDefinition{
		{ID: "claude", Label: "Claude Code", Binary: "claude", Adapter: AgentAdapterClaude},
		{ID: "codex", Label: "Codex", Binary: "codex", Adapter: AgentAdapterCodex},
		{ID: "gemini", Label: "Gemini CLI", Binary: "gemini", Adapter: AgentAdapterACP},
		{ID: "opencode", Label: "OpenCode", Binary: "opencode", Adapter: AgentAdapterACP},
		{ID: "kimi", Label: "Kimi Code", Binary: "kimi", Adapter: AgentAdapterACP},
	}
}

// LoadAgentDefinitions strictly reads a user-level agents.yaml file.
func LoadAgentDefinitions(path string) ([]AgentDefinition, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file agentTableFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("agent definitions: decode %s: %w", path, err)
	}
	if file.Version != agentTableVersion {
		return nil, fmt.Errorf("agent definitions: unsupported version %d (want %d)", file.Version, agentTableVersion)
	}
	if err := validateAgentDefinitions(file.Agents); err != nil {
		return nil, err
	}
	return file.Agents, nil
}

// SaveAgentDefinitions writes a canonical user-level agents.yaml file.
func SaveAgentDefinitions(path string, agents []AgentDefinition) error {
	if err := validateAgentDefinitions(agents); err != nil {
		return err
	}
	sorted := slices.Clone(agents)
	slices.SortFunc(sorted, func(a, b AgentDefinition) int { return strings.Compare(a.ID, b.ID) })
	data, err := yaml.Marshal(agentTableFile{Version: agentTableVersion, Agents: sorted})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func validateAgentDefinitions(agents []AgentDefinition) error {
	seen := map[string]bool{}
	for _, agent := range agents {
		if agent.ID == "" || agent.Label == "" || agent.Binary == "" {
			return fmt.Errorf("agent definitions: id, label and bin are required")
		}
		if seen[agent.ID] {
			return fmt.Errorf("agent definitions: duplicate id %q", agent.ID)
		}
		seen[agent.ID] = true
		switch agent.Adapter {
		case AgentAdapterACP, AgentAdapterClaude, AgentAdapterCodex:
		default:
			return fmt.Errorf("agent definitions: %q has unknown adapter %q", agent.ID, agent.Adapter)
		}
	}
	return nil
}
