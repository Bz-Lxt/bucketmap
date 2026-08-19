package wal

// FilterOp 返回 op 等于指定值的记录子集。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq 返回记录列表里最大的 seq；空集返回 0。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// SplitOp 把记录按 op 分组，返回 op -> records。
func SplitOp(recs []Record) map[string][]Record {
	out := make(map[string][]Record, 4)
	for _, rec := range recs {
		out[rec.Op] = append(out[rec.Op], rec)
	}
	return out
}

// Since 返回 seq > from 的记录。
func Since(recs []Record, from uint64) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq > from {
			out = append(out, rec)
		}
	}
	return out
}
