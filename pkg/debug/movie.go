package debug

import "fmt"

// MovieOptions configures deterministic fixed-rate frame capture.
type MovieOptions struct {
	Dir    string
	FPS    int
	Frames int
}

// Validate checks movie capture settings.
func (o MovieOptions) Validate() error {
	if o.Dir == "" {
		return fmt.Errorf("debug: movie output directory is required")
	}
	if o.FPS <= 0 || o.FPS > 240 {
		return fmt.Errorf("debug: movie FPS must be in 1..240")
	}
	if o.Frames < 0 {
		return fmt.Errorf("debug: movie frame count must be non-negative")
	}
	return nil
}
