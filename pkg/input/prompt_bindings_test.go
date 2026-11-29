package input

import (
	"testing"

	"github.com/nsgo-dev/nsgo/gamepad"
)

func TestPromptForBindingsUsesCurrentBindingAndGlyphSet(t *testing.T) {
	set := &GlyphSet{Version: GlyphSetVersion, Devices: map[string]map[string]Prompt{
		"keyboard": {"k": {Label: "[K]", Icon: "key_k", Glyph: "K"}},
		"xbox":     {"south": {Label: "[A]", Icon: "xbox_a", Glyph: "A"}},
	}}
	actions := NewActions()
	actions.Bind("jump", Key("k"))
	table := NewPromptTable()
	table.SetGlyphSet(set)
	tracker := NewDeviceTracker(nil, DeviceKeyboard)
	if got := table.PromptFor("jump", actions, tracker); got != (Prompt{Label: "[K]", Icon: "key_k", Glyph: "K"}) {
		t.Fatalf("keyboard prompt = %+v", got)
	}
	actions.Bind("jump", GamepadButton(gamepad.ButtonSouth))
	tracker.OnGamepad(DeviceGamepadXbox)
	if got := table.PromptForBindings("jump", actions, tracker); got.Glyph != "A" {
		t.Fatalf("gamepad prompt = %+v", got)
	}
}

func TestPromptForBindingsExplicitOverrideWins(t *testing.T) {
	actions := NewActions()
	actions.Bind("jump", Key("k"))
	table := NewPromptTable()
	table.SetGlyphSet(&GlyphSet{Version: GlyphSetVersion, Devices: map[string]map[string]Prompt{
		"keyboard": {"k": {Label: "[K]", Glyph: "K"}},
	}})
	table.Set("jump", DeviceKeyboard, Prompt{Label: "Custom", Glyph: "custom"})
	if got := table.PromptForBindings("jump", actions, NewDeviceTracker(nil, DeviceKeyboard)); got.Glyph != "custom" {
		t.Fatalf("override = %+v", got)
	}
}

func TestPromptForBindingsIncludesActiveContext(t *testing.T) {
	actions := NewActions()
	actions.PushContext(InputContext{Name: "menu", Bindings: map[string][]Input{"confirm": {Key("enter")}}})
	table := NewPromptTable()
	table.SetGlyphSet(&GlyphSet{Version: GlyphSetVersion, Devices: map[string]map[string]Prompt{
		"keyboard": {"enter": {Label: "[Enter]", Glyph: "Enter"}},
	}})
	if got := table.PromptForBindings("confirm", actions, NewDeviceTracker(nil, DeviceKeyboard)); got.Glyph != "Enter" {
		t.Fatalf("context prompt = %+v", got)
	}
}
