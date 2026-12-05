package cutscene

import (
	"fmt"
	"slices"
	"time"

	"github.com/nsgo-dev/game/pkg/anim3d"
	"github.com/nsgo-dev/game/pkg/loaderr"
	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/scene3d"
)

type springTrackRuntime struct {
	track  *Track
	ids    []string
	sim    *anim3d.SpringBones
	active bool
}

func (p *TimelinePlayer) initSpringTrack(ti int, tr *Track, hasScene3D bool) error {
	if tr.Spring == nil || !hasScene3D {
		if hasScene3D {
			return timelineFieldError(loaderr.Path("tracks", ti, "spring"), "cutscene: spring track requires spring settings")
		}
		p.springTracks = append(p.springTracks, springTrackRuntime{track: tr})
		return nil
	}
	rootNode := p.nodes3D[tr.Root]
	tipNode := p.nodes3D[tr.Tip]
	if rootNode == nil {
		return timelineFieldError(loaderr.Path("tracks", ti, "root"), fmt.Sprintf("cutscene: spring root %q is missing", tr.Root))
	}
	if tipNode == nil {
		return timelineFieldError(loaderr.Path("tracks", ti, "tip"), fmt.Sprintf("cutscene: spring tip %q is missing", tr.Tip))
	}
	nodeIDs := make(map[*scene3d.Node]string, len(p.nodes3D))
	for id, n := range p.nodes3D {
		nodeIDs[n] = id
	}
	var ids []string
	for n := tipNode; n != nil; n = n.Parent() {
		id := nodeIDs[n]
		if id == "" {
			break
		}
		ids = append(ids, id)
		if n == rootNode {
			break
		}
	}
	if len(ids) == 0 || ids[len(ids)-1] != tr.Root {
		return timelineFieldError(loaderr.Path("tracks", ti, "tip"), fmt.Sprintf("cutscene: spring tip %q is not a descendant of %q", tr.Tip, tr.Root))
	}
	for i, j := 0, len(ids)-1; i < j; i, j = i+1, j-1 {
		ids[i], ids[j] = ids[j], ids[i]
	}
	bones := make([]anim3d.BoneDesc, len(ids))
	for i, id := range ids {
		parent := i - 1
		if i == 0 {
			parent = -1
		}
		bones[i] = anim3d.BoneDesc{Name: id, Parent: parent, Rest: p.localTransform3D(id)}
	}
	rig, err := anim3d.NewRigFromBones(bones)
	if err != nil {
		return timelineFieldError(loaderr.Path("tracks", ti, "root"), err.Error())
	}
	s := tr.Spring
	gravity := math3d.Vec3{}
	if s.Gravity != nil {
		gravity = math3d.Vec3{X: s.Gravity[0], Y: s.Gravity[1], Z: s.Gravity[2]}
	}
	sim := anim3d.NewSpringBones(rig, anim3d.SpringChain{Root: ids[0], Tip: ids[len(ids)-1], Stiffness: s.Stiffness, Drag: s.Drag, Gravity: gravity, Radius: s.Radius})
	if s.Wind != nil {
		sim.SetWind(math3d.Vec3{X: s.Wind[0], Y: s.Wind[1], Z: s.Wind[2]})
	}
	for i, c := range s.Colliders {
		colliderNode, ok := p.nodes3D[c.Object]
		if !ok || colliderNode == nil || !slices.Contains(ids, c.Object) {
			return timelineFieldError(loaderr.Path("tracks", ti, "spring", "colliders", i, "object"), fmt.Sprintf("cutscene: spring collider object %q must be one of the chain nodes", c.Object))
		}
		sim.AddCollider(anim3d.SphereCollider{Bone: c.Object, Offset: vec3FromArray(c.Offset), Radius: c.Radius})
	}
	p.springTracks = append(p.springTracks, springTrackRuntime{track: tr, ids: ids, sim: sim})
	return nil
}

func vec3FromArray(v *[3]float32) math3d.Vec3 {
	if v == nil {
		return math3d.Vec3Zero()
	}
	return math3d.Vec3{X: v[0], Y: v[1], Z: v[2]}
}

func (p *TimelinePlayer) evalSpring(at time.Duration) {
	for i := range p.springTracks {
		rt := &p.springTracks[i]
		if rt.sim == nil || len(rt.ids) < 2 || !springTrackActive(rt.track, at) {
			continue
		}
		pose := anim3d.Pose{Joints: make([]math3d.Transform, len(rt.ids))}
		for i, id := range rt.ids {
			pose.Joints[i] = p.localTransform3D(id)
		}
		rt.sim.Reset()
		out := rt.sim.Apply(pose, math3d.Mat4Identity(), float32(at.Seconds()))
		for i := 0; i < len(rt.ids)-1 && i < len(out.Joints); i++ {
			p.writeLocalRot3D(rt.ids[i], out.Joints[i].Rot)
		}
	}
}

func springTrackActive(tr *Track, at time.Duration) bool {
	for _, cl := range tr.Clips {
		start, end := time.Duration(cl.Start), time.Duration(cl.Start)+time.Duration(cl.Duration)
		if at >= start && (at < end || (at == end && end > 0)) {
			return true
		}
	}
	return false
}
