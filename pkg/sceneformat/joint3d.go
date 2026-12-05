package sceneformat

// Joint3DComponent describes a 3D constraint between two body3d objects.
func Joint3DComponent() ComponentType {
	return ComponentType{Name: Joint3DComponentName, Doc: "3D rigid-body joint connecting two body3d objects.", Fields: []Field{
		{Name: "version", Kind: FieldInt, Default: PhysicsComponentVersion, Min: Float64(PhysicsComponentVersion), Max: Float64(PhysicsComponentVersion), Step: 1},
		{Name: "kind", Kind: FieldString, Default: "fixed", Enum: []string{"hinge", "ball", "slider", "fixed", "distance", "swingTwist", "sixDof"}},
		{Name: "bodyA", Kind: FieldString, Doc: "Object ID for the first body; empty uses the joint object."},
		{Name: "bodyB", Kind: FieldString, Doc: "Object ID for the second body."},
		{Name: "anchorX", Kind: FieldFloat}, {Name: "anchorY", Kind: FieldFloat}, {Name: "anchorZ", Kind: FieldFloat},
		{Name: "axisX", Kind: FieldFloat, Default: 0.0}, {Name: "axisY", Kind: FieldFloat, Default: 1.0}, {Name: "axisZ", Kind: FieldFloat},
		{Name: "limits", Kind: FieldBool, Default: false}, {Name: "min", Kind: FieldFloat}, {Name: "max", Kind: FieldFloat},
		{Name: "minDistance", Kind: FieldFloat}, {Name: "maxDistance", Kind: FieldFloat}, {Name: "stiffness", Kind: FieldFloat}, {Name: "damping", Kind: FieldFloat},
		{Name: "motorTargetVel", Kind: FieldFloat}, {Name: "motorMax", Kind: FieldFloat},
		{Name: "driveTarget", Kind: FieldFloat}, {Name: "driveStiffness", Kind: FieldFloat}, {Name: "driveDamping", Kind: FieldFloat}, {Name: "driveMax", Kind: FieldFloat},
		{Name: "breakForce", Kind: FieldFloat}, {Name: "breakTorque", Kind: FieldFloat}, {Name: "collideConnected", Kind: FieldBool, Default: false},
	}}
}
