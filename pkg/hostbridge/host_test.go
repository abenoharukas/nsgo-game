package hostbridge_test

import (
	"github.com/nsgo-dev/game/pkg/hostbridge"
	"testing"
)

func TestEventNamesStable(t *testing.T) {
	if hostbridge.EventPause != "pause" || hostbridge.EventLoadingProgress != "loadingProgress" || hostbridge.EventGameplayStart != "gameplayStart" {
		t.Fatal("host event contract changed")
	}
}
