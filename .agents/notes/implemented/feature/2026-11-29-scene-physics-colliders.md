# Scene physics collider shapes

Status: implemented

Scene collider2d and trigger2d definitions can describe capsule and segment shapes. The scene builder scales endpoints with the owning object's transform and creates the corresponding runtime physics shape. Existing box and circle definitions remain unchanged.
