package anim3d

import "testing"

func TestBoneMapRoundTripAndGuess(t *testing.T) {
	m, missing := GuessBoneMap([]string{"mixamorig:Hips", "mixamorig:Spine", "mixamorig:Head"})
	if m.Bones["Hips"] == "" {
		t.Fatal("hips not mapped")
	}
	if len(missing) == 0 {
		t.Fatal("expected missing bones")
	}
	b, e := EncodeBoneMap(m)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = DecodeBoneMap(b); e != nil {
		t.Fatal(e)
	}
}
