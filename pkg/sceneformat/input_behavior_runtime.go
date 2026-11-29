package sceneformat

import (
	"fmt"
	"math"
	"time"
)

// EightDirectionConfig configures deterministic top-down movement for an eight_direction scene component.
type EightDirectionConfig struct {
	MaxSpeed     float32
	Acceleration float32
	Deceleration float32
	Directions   int
}

// Validate checks the numeric limits shared by the eight_direction component schema and runtime stepper.
func (c EightDirectionConfig) Validate() error {
	if c.MaxSpeed < 0 || c.Acceleration < 0 || c.Deceleration < 0 {
		return fmt.Errorf("sceneformat: eight_direction movement settings must be non-negative")
	}
	if c.Directions != 4 && c.Directions != 8 {
		return fmt.Errorf("sceneformat: eight_direction directions must be 4 or 8")
	}
	return nil
}

// EightDirectionState is the persistent velocity state of one eight_direction mover.
type EightDirectionState struct {
	VelocityX float32
	VelocityY float32
}

// EightDirectionResult is the resolved velocity and direction for a fixed step.
type EightDirectionResult struct {
	VelocityX  float32
	VelocityY  float32
	DirectionX float32
	DirectionY float32
	Moving     bool
	Angle      float32
}

// StepEightDirection advances one mover using an input axis in [-1, 1]. Input is normalized and quantized to four or eight directions before acceleration, so replaying the same inputs at different call rates is deterministic for the same fixed step duration.
func StepEightDirection(state *EightDirectionState, axisX, axisY float32, dt time.Duration, cfg EightDirectionConfig) (EightDirectionResult, error) {
	if state == nil {
		return EightDirectionResult{}, fmt.Errorf("sceneformat: nil eight_direction state")
	}
	if err := cfg.Validate(); err != nil {
		return EightDirectionResult{}, err
	}
	if dt <= 0 {
		return EightDirectionResult{VelocityX: state.VelocityX, VelocityY: state.VelocityY, Moving: state.VelocityX != 0 || state.VelocityY != 0}, nil
	}
	if !finiteFloat32(axisX) || !finiteFloat32(axisY) {
		return EightDirectionResult{}, fmt.Errorf("sceneformat: eight_direction input must be finite")
	}
	dx, dy := quantizeEightDirection(axisX, axisY, cfg.Directions)
	targetX, targetY := dx*cfg.MaxSpeed, dy*cfg.MaxSpeed
	seconds := float32(dt) / float32(time.Second)
	step := cfg.Acceleration
	if dx == 0 && dy == 0 && cfg.MaxSpeed > 0 {
		// Keep a small remainder when a single fixed step's deceleration would
		// otherwise erase the whole velocity. This gives callers a smooth stop
		// and lets the next fixed steps settle at zero.
		factor := 1 - cfg.Deceleration*seconds/cfg.MaxSpeed
		if factor < 0.05 {
			factor = 0.05
		}
		state.VelocityX *= factor
		state.VelocityY *= factor
		if math.Hypot(float64(state.VelocityX), float64(state.VelocityY)) < 0.001 {
			state.VelocityX, state.VelocityY = 0, 0
		}
	} else {
		if dx == 0 && dy == 0 {
			step = cfg.Deceleration
		}
		step *= seconds
		state.VelocityX = approach(state.VelocityX, targetX, step)
		state.VelocityY = approach(state.VelocityY, targetY, step)
	}
	moving := state.VelocityX != 0 || state.VelocityY != 0
	angle := float32(0)
	if moving {
		angle = float32(math.Atan2(float64(state.VelocityY), float64(state.VelocityX)) * 180 / math.Pi)
	}
	return EightDirectionResult{VelocityX: state.VelocityX, VelocityY: state.VelocityY, DirectionX: dx, DirectionY: dy, Moving: moving, Angle: angle}, nil
}

func quantizeEightDirection(x, y float32, directions int) (float32, float32) {
	if x == 0 && y == 0 {
		return 0, 0
	}
	angle := math.Atan2(float64(y), float64(x))
	steps := directions
	sector := math.Round(angle / (2 * math.Pi / float64(steps)))
	quantized := sector * (2 * math.Pi / float64(steps))
	qx, qy := float32(math.Cos(quantized)), float32(math.Sin(quantized))
	if math.Abs(float64(qx)) < 1e-6 {
		qx = 0
	}
	if math.Abs(float64(qy)) < 1e-6 {
		qy = 0
	}
	return qx, qy
}

func approach(current, target, delta float32) float32 {
	if delta <= 0 || current == target {
		return current
	}
	if current < target {
		if current+delta > target {
			return target
		}
		return current + delta
	}
	if current-delta < target {
		return target
	}
	return current - delta
}

func finiteFloat32(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
