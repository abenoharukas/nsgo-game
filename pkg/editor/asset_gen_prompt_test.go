package editor

import "testing"

func TestComposeAssetPromptDeterministicAndFramed(t *testing.T) {
	brief := AssetStyleBrief{Summary: "watercolor, warm light, bold silhouettes"}
	cases := []struct {
		kind AssetGeneratorKind
		want string
	}{
		{AssetGenImages, "slime\n\nwatercolor, warm light, bold silhouettes\n\ntransparent background, full subject with comfortable margin"},
		{AssetGenSound, "slime\n\nwatercolor, warm light, bold silhouettes\n\nmatch the brief's tone and audio direction"},
	}
	for _, c := range cases {
		if got := ComposeAssetPrompt("slime", brief, c.kind); got != c.want {
			t.Fatalf("%s prompt = %q, want %q", c.kind, got, c.want)
		}
		if got := ComposeAssetPrompt("slime", brief, c.kind); got != c.want {
			t.Fatalf("%s second prompt = %q", c.kind, got)
		}
	}
	if got, want := ComposeAssetPrompt("  slime  ", AssetStyleBrief{}, AssetGenImages), "slime\n\ntransparent background, full subject with comfortable margin"; got != want {
		t.Fatalf("empty summary prompt = %q, want %q", got, want)
	}
}

func TestAssetReferenceHash(t *testing.T) {
	if got := AssetReferenceHash([]byte("reference")); got != "52367a6622b19f08825e915fad80c542ad4f4c34dbcebad9f5007994b3e39208" {
		t.Fatalf("hash = %s", got)
	}
}
