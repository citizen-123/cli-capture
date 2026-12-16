package protocol

import (
	"bytes"
	"io"
	"testing"

	"github.com/citizen-123/cli-capture/internal/capture"
)

func TestRetainedBodyKeepsABoundedCopy(t *testing.T) {
	var b RetainedBody
	small := []byte("event: tick\n\n")
	if _, err := io.Copy(io.Discard, b.Tee(bytes.NewReader(small))); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Data, small) || b.Truncated {
		t.Fatalf("retained %q truncated=%t, want the whole body", b.Data, b.Truncated)
	}

	var big RetainedBody
	body := bytes.Repeat([]byte("x"), capture.MaxRetainedWireBodyBytes+1)
	n, err := io.Copy(io.Discard, big.Tee(bytes.NewReader(body)))
	if err != nil || n != int64(len(body)) {
		t.Fatalf("tee passed %d bytes, err %v, want the whole stream", n, err)
	}
	if len(big.Data) != capture.MaxRetainedWireBodyBytes || !big.Truncated {
		t.Fatalf("retained %d bytes truncated=%t, want the budget and truncated", len(big.Data), big.Truncated)
	}
	if cap(big.Data) > capture.MaxRetainedWireBodyBytes {
		t.Fatalf("retained capacity %d exceeds the budget", cap(big.Data))
	}
}
