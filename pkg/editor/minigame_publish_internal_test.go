package editor

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildNSGoPublishArgsMiniGameTarget(t *testing.T) {
	for _, tc := range []struct {
		name     string
		platform string
		dest     PublishDestination
		targets  []string
		want     string
		wantErr  string
	}{
		{name: "mini program", platform: "miniprogram", dest: PublishDestWeChat, targets: []string{"miniprogram_wechat"}, want: "miniprogram_wechat"},
		{name: "mini program ignores mini game targets", platform: "miniprogram", dest: PublishDestDouyin, targets: []string{"minigame_douyin"}, want: "miniprogram_douyin"},
		{name: "mini game", platform: "minigame", dest: PublishDestWeChat, targets: []string{"minigame_wechat"}, want: "minigame_wechat"},
		{name: "mini game douyin", platform: "minigame", dest: PublishDestDouyin, targets: []string{"minigame_wechat", "minigame_douyin"}, want: "minigame_douyin"},
		{name: "mini game whole platform", platform: "minigame", dest: PublishDestDouyin, targets: []string{"minigame"}, want: "minigame_douyin"},
		{name: "mini game without targets", platform: "minigame", dest: PublishDestDouyin, want: "minigame_douyin"},
		{name: "mini game provider not built", platform: "minigame", dest: PublishDestDouyin, targets: []string{"minigame_wechat"}, wantErr: "add minigame_douyin to its targets"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, err := buildNSGoPublishArgs(ReleaseUploadRequest{Platform: tc.platform, Targets: tc.targets, Destination: tc.dest, Version: "1.2.3"})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"publish", "miniprogram", "-target", tc.want, "-version", "1.2.3"}; !reflect.DeepEqual(args, want) {
				t.Fatalf("args = %q, want %q", args, want)
			}
		})
	}
}

func TestDefaultPublishDestinationForMiniGamePreset(t *testing.T) {
	for _, tc := range []struct {
		resolved []string
		want     PublishDestination
	}{
		{resolved: []string{"minigame_wechat", "minigame_douyin"}, want: PublishDestWeChat},
		{resolved: []string{"minigame_douyin"}, want: PublishDestDouyin},
		// An NSGo without the minigame group leaves the bare platform unexpanded.
		{resolved: []string{"minigame"}, want: PublishDestWeChat},
		{resolved: nil, want: PublishDestWeChat},
	} {
		if got, _ := defaultPublishDestinationForPreset("minigame", tc.resolved); got != tc.want {
			t.Errorf("defaultPublishDestinationForPreset(minigame, %q) = %s, want %s", tc.resolved, got, tc.want)
		}
	}
}

func TestMiniGamePreflightNamesMiniGameAppIDKey(t *testing.T) {
	err := ValidateMiniProgramPreflight(MiniProgramPreflight{Provider: "douyin", MiniGame: true, Version: "1.0.0", UploadKey: strings.Repeat("k", 16)})
	if err == nil || !strings.Contains(err.Error(), "minigame.appid.douyin") {
		t.Fatalf("mini game preflight without an AppID: %v", err)
	}
	err = ValidateMiniProgramPreflight(MiniProgramPreflight{Provider: "douyin", Version: "1.0.0", UploadKey: strings.Repeat("k", 16)})
	if err == nil || !strings.Contains(err.Error(), "miniprogram.appid.douyin") {
		t.Fatalf("mini program preflight without an AppID: %v", err)
	}
	if got := miniAppIDKey("minigame", "wechat"); got != "minigame.appid.wechat" {
		t.Fatalf("miniAppIDKey(minigame) = %q", got)
	}
	if got := miniAppIDKey("miniprogram", "wechat"); got != "miniprogram.appid.wechat" {
		t.Fatalf("miniAppIDKey(miniprogram) = %q", got)
	}
}
