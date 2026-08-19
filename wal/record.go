package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是 WAL 帧的魔数，用于校验文件是否被截断或写坏。
const Magic uint32 = 0x42554B4D // "BUKM"

// Record 是一条预写日志记录。
// Body 用 RawMessage，由调用方按 Op 自行反序列化。
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode 把一条记录编码成 帧头 + 载荷。
// 帧头 8 字节：4 字节魔数 + 4 字节大端长度。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode 解码一帧；要求长度与魔数都匹配。
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// SizeOf 返回编码后帧的字节数（含帧头），供截断时按偏移定位用。
func SizeOf(payloadLen int) int { return 8 + payloadLen }
