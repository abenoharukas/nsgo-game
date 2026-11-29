package save

// DirtyState tracks unsaved progress and provides a close decision contract.
type DirtyState struct{ Dirty bool }

// CloseDecision describes the action for a dirty save state.
type CloseDecision uint8

const (
	CloseAllow CloseDecision = iota
	ClosePrompt
	CloseSave
)

func (s DirtyState) Decide(saveAvailable bool) CloseDecision {
	if !s.Dirty {
		return CloseAllow
	}
	if saveAvailable {
		return CloseSave
	}
	return ClosePrompt
}
