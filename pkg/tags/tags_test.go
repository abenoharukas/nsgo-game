package tags

import "testing"

func TestContainerHierarchyAndReferences(t *testing.T) {
	c := Container{}
	c.Add("status.debuff")
	c.Add("status.debuff")
	if !c.Has("status.debuff.stun") || !c.HasExact("status.debuff") {
		t.Fatal("parent match failed")
	}
	c.Remove("status.debuff")
	if !c.HasExact("status.debuff") {
		t.Fatal("reference removed too early")
	}
	if !(Query{All: []string{"status"}}).Match(c) {
		t.Fatal("query failed")
	}
}
