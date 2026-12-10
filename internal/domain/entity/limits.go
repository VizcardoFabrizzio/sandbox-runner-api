package entity

type Limits struct {
	MaxCodeBytes     int
	MinTimeoutMS     int
	DefaultTimeoutMS int
	MaxTimeoutMS     int
	MinMemoryMB      int
	DefaultMemoryMB  int
	MaxMemoryMB      int
	MaxOutputBytes   int
}

func (l Limits) ClampTimeout(ms int) int {
	if ms <= 0 {
		return l.DefaultTimeoutMS
	}
	if ms < l.MinTimeoutMS {
		return l.MinTimeoutMS
	}
	if ms > l.MaxTimeoutMS {
		return l.MaxTimeoutMS
	}
	return ms
}

func (l Limits) ClampMemory(mb int) int {
	if mb <= 0 {
		return l.DefaultMemoryMB
	}
	if mb < l.MinMemoryMB {
		return l.MinMemoryMB
	}
	if mb > l.MaxMemoryMB {
		return l.MaxMemoryMB
	}
	return mb
}
