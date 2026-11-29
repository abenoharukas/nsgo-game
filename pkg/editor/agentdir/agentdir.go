// Package agentdir discovers local coding-agent binaries without sending prompts.
package agentdir

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go.yaml.in/yaml/v3"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type SignInState string

const (
	SignIn    SignInState = "signed_in"
	SignedOut SignInState = "signed_out"
	Unknown   SignInState = "unknown"
)

type Model struct {
	ID     string   `yaml:"id"`
	Label  string   `yaml:"label,omitempty"`
	Effort []string `yaml:"effort,omitempty"`
}
type Info struct {
	Name    string      `yaml:"name"`
	Path    string      `yaml:"path"`
	Version string      `yaml:"version,omitempty"`
	SignIn  SignInState `yaml:"signIn"`
	Models  []Model     `yaml:"models,omitempty"`
	Checked time.Time   `yaml:"checked"`
}

var safe = regexp.MustCompile(`^[A-Za-z0-9._:/@+-]{1,128}$`)

func ValidateModelID(v string) error {
	if !safe.MatchString(v) {
		return fmt.Errorf("agentdir: invalid model id %q", v)
	}
	return nil
}
func Probe(ctx context.Context, name, path string) (Info, error) {
	if path == "" {
		return Info{}, errors.New("agentdir: empty binary path")
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, path, "--version")
	out, err := cmd.Output()
	if err != nil {
		return Info{Name: name, Path: path, SignIn: Unknown}, err
	}
	return Info{Name: name, Path: path, Version: strings.TrimSpace(string(out)), SignIn: SignIn, Checked: time.Now()}, nil
}

type Cache struct {
	Version int    `yaml:"version"`
	Agents  []Info `yaml:"agents,omitempty"`
}

func EncodeCache(c Cache) ([]byte, error) {
	if c.Version == 0 {
		c.Version = 1
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(c); err != nil {
		return nil, err
	}
	return b.Bytes(), e.Close()
}
func DecodeCache(data []byte) (Cache, error) {
	var c Cache
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return Cache{}, err
	}
	if c.Version != 1 {
		return Cache{}, fmt.Errorf("agentdir: unsupported cache version %d", c.Version)
	}
	return c, nil
}
