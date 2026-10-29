package runner

// maxCapturedOutput bounds how much stdout/stderr we ever hold in memory
// for a single command, so a misbehaving process can't exhaust the heap.
const maxCapturedOutput = 1 << 20 // 1 MiB

// bufferCap is an io.Writer that keeps at most maxCapturedOutput bytes,
// silently dropping anything beyond that.
type bufferCap struct {
	data []byte
}

func (b *bufferCap) Write(p []byte) (int, error) {
	if len(b.data) >= maxCapturedOutput {
		return len(p), nil
	}
	remaining := maxCapturedOutput - len(b.data)
	if len(p) > remaining {
		b.data = append(b.data, p[:remaining]...)
	} else {
		b.data = append(b.data, p...)
	}
	return len(p), nil
}

func (b *bufferCap) String() string {
	return string(b.data)
}
