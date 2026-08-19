package types

import "errors"

// 节点状态。Join 后进入 Active，Leave 后进入 Removed。
// Leaving 是过渡态：节点仍在环上但标记为正在摘除，便于 Migrate 计算迁出键。
const (
	StatusActive  = "active"
	StatusLeaving = "leaving"
	StatusRemoved = "removed"
)

// 持久化操作类型，写进 WAL 的 Op 字段。
const (
	OpJoin     = "join"
	OpLeave    = "leave"
	OpRebalance = "rebalance"
	OpMigrate  = "migrate"
	OpSnapshot = "snapshot"
)

// Node 表示一个一致性哈希节点。
type Node struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
	Status string `json:"status"`
	VNodes int    `json:"vnodes"`
}

// Placement 描述一个键被路由到哪个节点，附带落在哪个虚拟槽位。
type Placement struct {
	Key    string `json:"key"`
	Node   string `json:"node"`
	Slot   uint64 `json:"slot"`
	Reason string `json:"reason,omitempty"`
}

// Migration 描述一次 from->to 的键迁移计划。
type Migration struct {
	From         string   `json:"from"`
	To           string   `json:"to"`
	Keys         []string `json:"keys"`
	Count        int      `json:"count"`
	TargetWeight int      `json:"target_weight,omitempty"`
}

// Snapshot 是环在某一时刻的可序列化快照，落盘后用于恢复。
type Snapshot struct {
	Nodes  []Node   `json:"nodes"`
	Slots  []uint64 `json:"slots"`
	Owner  []string `json:"owner"`
	Seq    uint64   `json:"seq"`
	Stamp  string   `json:"stamp"`
}

// 公开错误。Locate 找不到可用节点、Join 重名等都收敛到这些。
var (
	ErrNotFound = errors.New("not found")
	ErrEmpty    = errors.New("empty ring")
	ErrInvalid  = errors.New("invalid")
	ErrConflict = errors.New("conflict")
	ErrCanceled = errors.New("canceled")
	ErrExist    = errors.New("exist")
)

// 识别取消错误：把 ctx.Err 与自身错误都视作取消。
func IsCanceled(err error) bool {
	return err == ErrCanceled || (err != nil && err.Error() == "context canceled")
}
