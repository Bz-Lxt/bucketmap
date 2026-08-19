package wal

import "encoding/json"

// Body 是 Op 对应的载荷结构集合。每条记录的 Body 都用这些类型之一编码。

// JoinBody 描述一次 Join 动作。
type JoinBody struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

// LeaveBody 描述一次 Leave 动作。
type LeaveBody struct {
	Name string `json:"name"`
}

// RebalanceBody 描述一次重算动作，记录参与键。
type RebalanceBody struct {
	Keys []string `json:"keys"`
	Seq  uint64   `json:"seq"`
}

// MigrateBody 描述一次迁移动作。
type MigrateBody struct {
	From         string   `json:"from"`
	To           string   `json:"to"`
	Keys         []string `json:"keys"`
	TargetWeight int      `json:"target_weight,omitempty"`
}

// SnapshotBody 描述一次快照写入。
type SnapshotBody struct {
	Seq   uint64 `json:"seq"`
	Stamp string `json:"stamp"`
}

// EncodeJoin 构造一条 Join 记录的 Body。
func EncodeJoin(name string, weight int) (json.RawMessage, error) {
	return json.Marshal(JoinBody{Name: name, Weight: weight})
}

// EncodeLeave 构造一条 Leave 记录的 Body。
func EncodeLeave(name string) (json.RawMessage, error) {
	return json.Marshal(LeaveBody{Name: name})
}

// DecodeJoin 解码 Join 记录。
func DecodeJoin(raw json.RawMessage) (JoinBody, error) {
	var b JoinBody
	err := json.Unmarshal(raw, &b)
	return b, err
}

// DecodeLeave 解码 Leave 记录。
func DecodeLeave(raw json.RawMessage) (LeaveBody, error) {
	var b LeaveBody
	err := json.Unmarshal(raw, &b)
	return b, err
}

// DecodeRebalance 解码 Rebalance 记录。
func DecodeRebalance(raw json.RawMessage) (RebalanceBody, error) {
	var b RebalanceBody
	err := json.Unmarshal(raw, &b)
	return b, err
}

// DecodeMigrate 解码 Migrate 记录。
func DecodeMigrate(raw json.RawMessage) (MigrateBody, error) {
	var b MigrateBody
	err := json.Unmarshal(raw, &b)
	return b, err
}

// EncodeMigrate 构造一条 Migrate 记录的 Body。
func EncodeMigrate(b MigrateBody) (json.RawMessage, error) {
	return json.Marshal(b)
}

// EncodeJSON 是通用 JSON 编码快捷方式，避免调用方各自 import encoding/json。
func EncodeJSON(v any) (json.RawMessage, error) {
	return json.Marshal(v)
}
