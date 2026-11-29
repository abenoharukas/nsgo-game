package sceneformat_test

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/sceneformat"
)

func TestStepEightDirectionQuantizesAndAccelerates(t *testing.T) {
	state := sceneformat.EightDirectionState{}
	cfg := sceneformat.EightDirectionConfig{MaxSpeed: 120, Acceleration: 600, Deceleration: 1000, Directions: 8}
	step, err := sceneformat.StepEightDirection(&state, 1, 1, 100*time.Millisecond, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if step.DirectionX <= 0.7 || step.DirectionY <= 0.7 || math.Abs(float64(step.VelocityX-step.VelocityY)) > 0.001 {
		t.Fatalf("diagonal step = %+v, want equal positive axes", step)
	}
	stop, err := sceneformat.StepEightDirection(&state, 0, 0, 100*time.Millisecond, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !stop.Moving || stop.VelocityX <= 0 || stop.VelocityX >= step.VelocityX {
		t.Fatalf("deceleration = %+v, want a slower non-zero velocity", stop)
	}
}

func TestStepEightDirectionFourWayAndValidation(t *testing.T) {
	state := sceneformat.EightDirectionState{}
	step, err := sceneformat.StepEightDirection(&state, 0.8, 0.9, time.Second, sceneformat.EightDirectionConfig{MaxSpeed: 10, Acceleration: 100, Directions: 4})
	if err != nil {
		t.Fatal(err)
	}
	if step.DirectionX != 0 || step.DirectionY != 1 || step.Angle != 90 {
		t.Fatalf("four-way quantization = %+v, want up", step)
	}
	if _, err := sceneformat.StepEightDirection(&state, 0, 0, time.Second, sceneformat.EightDirectionConfig{Directions: 6}); err == nil {
		t.Fatal("accepted unsupported direction count")
	}
	if _, err := sceneformat.StepEightDirection(&state, float32(math.NaN()), 0, time.Second, sceneformat.EightDirectionConfig{Directions: 8}); err == nil {
		t.Fatal("accepted non-finite input")
	}
}
