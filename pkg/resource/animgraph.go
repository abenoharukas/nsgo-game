package resource

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/loaderr"
	"io/fs"
)

// AnimGraph is a text-authored 3D animation graph with layers and state machines.
type AnimGraph struct {
	Header `yaml:",inline"`
	Name   string           `yaml:"name,omitempty"`
	Model  string           `yaml:"model"`
	Params []AnimGraphParam `yaml:"params,omitempty"`
	Root   AnimGraphRoot    `yaml:"root"`
}
type AnimGraphParam struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}
type AnimGraphRoot struct {
	Layers []AnimGraphLayer `yaml:"layers"`
}
type AnimGraphLayer struct {
	Name    string            `yaml:"name"`
	Machine *AnimGraphMachine `yaml:"machine,omitempty"`
	OneShot *AnimGraphOneShot `yaml:"oneShot,omitempty"`
	Mask    *AnimGraphMask    `yaml:"mask,omitempty"`
	Mode    string            `yaml:"mode,omitempty"`
}
type AnimGraphMachine struct {
	Entry       string                `yaml:"entry"`
	States      []AnimGraphState      `yaml:"states"`
	Transitions []AnimGraphTransition `yaml:"transitions,omitempty"`
}
type AnimGraphState struct {
	Name    string            `yaml:"name"`
	Clip    string            `yaml:"clip,omitempty"`
	Blend1D *AnimGraphBlend1D `yaml:"blend1d,omitempty"`
}
type AnimGraphBlend1D struct {
	Param   string            `yaml:"param"`
	Samples []AnimGraphSample `yaml:"samples"`
}
type AnimGraphSample struct {
	At   float32 `yaml:"at"`
	Clip string  `yaml:"clip"`
}
type AnimGraphTransition struct {
	From  string  `yaml:"from"`
	To    string  `yaml:"to"`
	When  string  `yaml:"when,omitempty"`
	XFade float32 `yaml:"xfade,omitempty"`
}
type AnimGraphOneShot struct {
	Clip    string  `yaml:"clip"`
	Fire    string  `yaml:"fire"`
	FadeIn  float32 `yaml:"fadeIn,omitempty"`
	FadeOut float32 `yaml:"fadeOut,omitempty"`
}
type AnimGraphMask struct {
	Branch string  `yaml:"branch"`
	Weight float32 `yaml:"weight,omitempty"`
}

func (a *AnimGraph) Kind() Kind { return KindAnimGraph }
func (a *AnimGraph) Validate() error {
	if a == nil {
		return loaderr.Errorf("", "provide animgraph", "resource: nil animgraph")
	}
	if err := a.Header.validate(KindAnimGraph); err != nil {
		return err
	}
	if !fs.ValidPath(a.Model) || a.Model == "." {
		return fmt.Errorf("resource: animgraph model path is invalid")
	}
	seen := map[string]bool{}
	for _, p := range a.Params {
		if p.Name == "" || seen[p.Name] {
			return fmt.Errorf("resource: animgraph duplicate parameter")
		}
		seen[p.Name] = true
	}
	for _, l := range a.Root.Layers {
		if l.Name == "" {
			return fmt.Errorf("resource: animgraph layer has empty name")
		}
	}
	return nil
}
