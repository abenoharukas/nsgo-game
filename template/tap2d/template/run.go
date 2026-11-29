package main

import "time"

type difficulty struct{ StartSpeed, SpeedStep, Gap, ObstacleWidth float64 }

func defaultDifficulty() difficulty {
	return difficulty{StartSpeed: .22, SpeedStep: .012, Gap: .58, ObstacleWidth: .08}
}

type obstacle struct{ X, Width float64 }

type run struct {
	Difficulty difficulty
	Score      int
	Distance   float64
	PlayerX    float64
	Obstacles  []obstacle
	GameOver   bool
}

func newRun(d difficulty) *run { r := &run{Difficulty: d}; r.Reset(); return r }
func (r *run) Reset() {
	r.Score, r.Distance, r.PlayerX, r.Obstacles, r.GameOver = 0, 0, .18, nil, false
	r.Obstacles = append(r.Obstacles, obstacle{X: .82, Width: r.Difficulty.ObstacleWidth})
}
func (r *run) speed() float64 {
	return r.Difficulty.StartSpeed + float64(r.Score)*r.Difficulty.SpeedStep
}
func (r *run) Tap() bool {
	if r.GameOver {
		return false
	}
	r.PlayerX += .12
	if r.PlayerX > .82 {
		r.PlayerX = .18
	}
	r.Score++
	return true
}
func (r *run) Step(dt time.Duration) {
	if r.GameOver {
		return
	}
	r.Distance += r.speed() * dt.Seconds()
	for i := range r.Obstacles {
		r.Obstacles[i].X -= r.speed() * dt.Seconds()
	}
	for _, o := range r.Obstacles {
		if o.X < r.PlayerX+0.05 && o.X+o.Width > r.PlayerX {
			r.GameOver = true
			return
		}
	}
	if len(r.Obstacles) == 0 || r.Obstacles[len(r.Obstacles)-1].X < r.Difficulty.Gap {
		r.Obstacles = append(r.Obstacles, obstacle{X: 1, Width: r.Difficulty.ObstacleWidth})
	}
	if r.Obstacles[0].X+r.Obstacles[0].Width < 0 {
		r.Obstacles = r.Obstacles[1:]
	}
}
