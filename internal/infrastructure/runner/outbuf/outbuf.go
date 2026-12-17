package outbuf

import "bytes"

type Limited struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

func NewLimited(max int) *Limited {
	return &Limited{max: max}
}

func (b *Limited) Write(p []byte) (int, error) {
	if b.max <= 0 {
		return b.buf.Write(p)
	}

	remaining := b.max - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}

	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}

	return b.buf.Write(p)
}

func (b *Limited) String() string {
	return b.buf.String()
}

func (b *Limited) Truncated() bool {
	return b.truncated
}
