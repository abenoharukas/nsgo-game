package liveops

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"time"

	"go.yaml.in/yaml/v3"
)

// AdsVersion is the schema version of an ads.yaml file.
const AdsVersion = 1

// AdsSchemaURL is the JSON Schema URL emitted by EncodeAds.
const AdsSchemaURL = "https://game.nsgo.dev/schemas/ads.v1.json"

const adsSchemaComment = "# yaml-language-server: $schema=" + AdsSchemaURL

// AdPlacement declares a host placement and its platform unit ID.
type AdPlacement struct {
	Name   string `yaml:"name"`
	Kind   AdKind `yaml:"kind"`
	UnitID string `yaml:"unitId"`
}

// AdsConfig is the versioned, platform-neutral portion of ads.yaml.
type AdsConfig struct {
	Version              int           `yaml:"version"`
	InterstitialInterval time.Duration `yaml:"-"`
	InterstitialCap      int           `yaml:"interstitialCap,omitempty"`
	Placements           []AdPlacement `yaml:"placements,omitempty"`
}

type adsConfigWire struct {
	Version              int           `yaml:"version"`
	InterstitialInterval string        `yaml:"interstitialInterval,omitempty"`
	InterstitialCap      int           `yaml:"interstitialCap,omitempty"`
	Placements           []AdPlacement `yaml:"placements,omitempty"`
}

// ParseAds parses a strict versioned ads.yaml document.
func ParseAds(data []byte) (*AdsConfig, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var wire adsConfigWire
	if err := dec.Decode(&wire); err != nil {
		return nil, fmt.Errorf("liveops: parse ads.yaml: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("liveops: ads.yaml has trailing YAML documents")
		}
		return nil, fmt.Errorf("liveops: parse ads.yaml: %w", err)
	}
	interval := time.Duration(0)
	if wire.InterstitialInterval != "" {
		var err error
		interval, err = time.ParseDuration(wire.InterstitialInterval)
		if err != nil || interval < 0 {
			return nil, fmt.Errorf("liveops: invalid interstitialInterval %q", wire.InterstitialInterval)
		}
	}
	cfg := &AdsConfig{Version: wire.Version, InterstitialInterval: interval, InterstitialCap: wire.InterstitialCap, Placements: wire.Placements}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// EncodeAds writes canonical YAML with a stable field and placement order.
func EncodeAds(cfg *AdsConfig) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	wire := adsConfigWire{Version: cfg.Version, InterstitialCap: cfg.InterstitialCap, Placements: cfg.Placements}
	if cfg.InterstitialInterval > 0 {
		wire.InterstitialInterval = cfg.InterstitialInterval.String()
	}
	b, err := yaml.Marshal(wire)
	if err != nil {
		return nil, err
	}
	return append([]byte(adsSchemaComment+"\n"), b...), nil
}

// Validate checks the ads file's version, caps, durations and placement vocabulary.
func (c *AdsConfig) Validate() error {
	if c == nil || c.Version != AdsVersion {
		return fmt.Errorf("liveops: ads version must be %d", AdsVersion)
	}
	if c.InterstitialInterval < 0 || c.InterstitialCap < 0 {
		return errors.New("liveops: ad interval and cap cannot be negative")
	}
	seen := make(map[string]struct{}, len(c.Placements))
	for _, p := range c.Placements {
		if p.Name == "" || p.UnitID == "" {
			return errors.New("liveops: ad placement needs a name and unitId")
		}
		if p.Kind != Rewarded && p.Kind != Interstitial && p.Kind != Banner {
			return fmt.Errorf("liveops: unknown ad kind %q", p.Kind)
		}
		if _, ok := seen[p.Name]; ok {
			return fmt.Errorf("liveops: duplicate ad placement %q", p.Name)
		}
		seen[p.Name] = struct{}{}
	}
	return nil
}
