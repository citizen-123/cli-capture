package protocol

import (
	"io"

	"github.com/citizen-123/cli-capture/internal/capture"
)

// RetainedBody keeps a bounded copy of a body that streams through the proxy.
// It copies what it keeps, so it never holds a reader's buffer. Data stays
// within the shared wire-body budget, and Truncated reports anything past it.
type RetainedBody struct {
	Data      []byte
	Truncated bool
}

// Tee returns a reader that retains everything read from r.
func (b *RetainedBody) Tee(r io.Reader) io.Reader { return retainingReader{r, b} }

func (b *RetainedBody) retain(p []byte) {
	remaining := capture.MaxRetainedWireBodyBytes - len(b.Data)
	if len(p) > remaining {
		p = p[:max(remaining, 0)]
		b.Truncated = true
	}
	if needed := len(b.Data) + len(p); needed > cap(b.Data) {
		// Grow by doubling, but never past the budget, which append would do.
		next := make([]byte, len(b.Data), min(max(2*cap(b.Data), needed), capture.MaxRetainedWireBodyBytes))
		copy(next, b.Data)
		b.Data = next
	}
	b.Data = append(b.Data, p...)
}

type retainingReader struct {
	r io.Reader
	b *RetainedBody
}

func (r retainingReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.b.retain(p[:n])
	return n, err
}
