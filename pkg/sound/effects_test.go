package sound_test
import("testing";"github.com/nsgo-dev/game/pkg/sound")
func TestDynamicsEffects(t *testing.T){s:=[]float64{2,-2,.2};fx:=sound.Limiter(-6);fx.ProcessSamples(s,48000,1);if s[0]>.51||s[1]<-.51{t.Fatal(s)};sound.Compressor(-6,4,1,1).ProcessSamples(s,48000,1);sound.EQ(6).ProcessSamples(s,48000,1)}
