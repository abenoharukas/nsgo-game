package battle

import "testing"

func TestStatesDamageBlockExpireAndApply(t *testing.T) {
	poison := State{ID: "poison", Turns: 2, Damage: 2}
	sleep := State{ID: "sleep", Turns: 1, CannotAct: true}
	r := New([]Fighter{{ID: "hero", HP: 10, Attack: 10}}, []Fighter{{ID: "slime", HP: 40}}, Rules{}, nil)
	first := r.Resolve([]Command{{Actor: Ref{PartySide, 0}, Action: Action{Scope: OneEnemy, Power: 1, AddState: &poison}, Target: 0}})
	if len(first) != 2 || first[1].Kind != StateAdded || r.Troop[0].States[0].ID != "poison" {
		t.Fatalf("apply events=%+v troop=%+v", first, r.Troop)
	}
	second := r.Resolve([]Command{{Actor: Ref{PartySide, 0}, Action: Action{Scope: OneEnemy, Power: 1, AddState: &sleep}, Target: 0}})
	if r.Troop[0].HP != 16 || len(second) == 0 || second[len(second)-1].Kind != StateAdded {
		t.Fatalf("second events=%+v troop=%+v", second, r.Troop)
	}
	third := r.Resolve([]Command{{Actor: Ref{TroopSide, 0}, Action: Action{Scope: OneEnemy, Power: 9}, Target: 0}, {Actor: Ref{PartySide, 0}, Action: Action{Scope: OneEnemy, Power: 1}, Target: 0}})
	if r.Troop[0].HP != 3 || !hasEvent(third, StateBlocked) || !hasEvent(third, StateExpired) {
		t.Fatalf("blocked/expire events=%+v troop=%+v", third, r.Troop)
	}
}

func hasEvent(events []Event, kind EventKind) bool {
	for _, event := range events {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
