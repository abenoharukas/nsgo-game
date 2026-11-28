
## Broadcast groups

`gameserver.Group` is an ordered peer set for rooms, teams and spectators. Add and remove IDs as membership changes, then call `Group.Broadcast(tx, channel, payload, except...)`; it returns only the IDs whose sends failed. `Room.Broadcast` provides the same operation for current room members.
