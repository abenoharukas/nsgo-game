
## 广播组

`gameserver.Group` 是用于房间、队伍和观众的有序 peer 集合。随着成员变化调用 `Add` 与 `Remove`，然后调用 `Group.Broadcast(tx, channel, payload, except...)`；返回值只包含发送失败的 ID。`Room.Broadcast` 为当前房间成员提供相同操作。
