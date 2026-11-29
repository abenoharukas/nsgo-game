package game

// QuitDecision is the result of evaluating an application quit request.
type QuitDecision uint8

const (
	QuitAllow QuitDecision = iota
	QuitAsk
	QuitSaveAndAllow
)

// QuitGuard evaluates whether a quit request needs a user decision. It keeps
// platform wiring out of game logic so desktop and mobile adapters can share
// the same fail-safe policy.
type QuitGuard struct {
	Unsaved func() bool
	Save    func() error
}

// Decide returns QuitAsk only for non-forced requests with unsaved progress.
// Forced requests attempt Save and then allow the quit even when saving fails.
func (g QuitGuard) Decide(forced bool) QuitDecision {
	if forced {
		return QuitSaveAndAllow
	}
	if g.Unsaved != nil && g.Unsaved() {
		return QuitAsk
	}
	return QuitAllow
}

// SaveForced performs the best-effort save used by forced shutdown paths.
func (g QuitGuard) SaveForced() error {
	if g.Save == nil {
		return nil
	}
	return g.Save()
}
