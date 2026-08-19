package clock

import "time"

// Format 把时间序列化为 "2006-01-02 15:04:05" 的北京时间字符串。
// 零值返回空串，避免把 0001-01-01 写进持久层。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02 15:04:05")
}

// Parse 把 Format 产出的字符串还原成东八区时间；空串返回零值。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

// Since 计算两个业务时间之差；任一为零时返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 在 t 基础上推进 sec 秒；0 直接返回原值。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Zone 返回东八区固定时区对象，调用方应复用它而不是反复构造。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// SameDay 判断两个时间是否落在同一自然日（按东八区）。
func SameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	a = a.In(Zone())
	b = b.In(Zone())
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// MustParse 与 Parse 一致，解析失败时 panic，仅用于编译期常量或测试桩。
func MustParse(s string) time.Time {
	t, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return t
}
