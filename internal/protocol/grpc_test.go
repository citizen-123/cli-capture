package protocol

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"
	"testing"

	"github.com/citizen-123/cli-capture/internal/capture"
)

// frameGRPC builds a gRPC length-prefixed message.
func frameGRPC(payload []byte) []byte {
	out := make([]byte, 5+len(payload))
	out[0] = 0 // uncompressed
	binary.BigEndian.PutUint32(out[1:5], uint32(len(payload)))
	copy(out[5:], payload)
	return out
}

// TestGRPCFramerParsesAcrossReads feeds two messages through the framer using a
// deliberately tiny read buffer, so message boundaries fall mid-read, proving
// the framer reassembles from the accumulation buffer, not per-Read.
func TestGRPCFramerParsesAcrossReads(t *testing.T) {
	var stream bytes.Buffer
	stream.Write(frameGRPC([]byte("first")))
	stream.Write(frameGRPC([]byte("second-and-longer")))

	var got [][]byte
	fr := NewGRPCFramer(&stream, func(m GRPCMessage) {
		got = append(got, append([]byte(nil), m.Data...))
	})

	// Drain with a 3-byte buffer to force fragmentation.
	buf := make([]byte, 3)
	for {
		_, err := fr.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read: %v", err)
		}
	}

	if len(got) != 2 {
		t.Fatalf("want 2 messages, got %d", len(got))
	}
	if string(got[0]) != "first" || string(got[1]) != "second-and-longer" {
		t.Errorf("messages mismatch: %q, %q", got[0], got[1])
	}
}

// TestGRPCFramerPassesBytesThrough: the framer must not alter the stream.
func TestGRPCFramerPassesBytesThrough(t *testing.T) {
	orig := append(frameGRPC([]byte("abc")), frameGRPC([]byte("de"))...)
	fr := NewGRPCFramer(bytes.NewReader(orig), func(GRPCMessage) {})
	out, err := io.ReadAll(fr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, orig) {
		t.Errorf("framer altered the stream")
	}
}

// TestGRPCTamperReaderEditsAndDrops verifies that the tamper reader drops and
// edits selected messages while passing other messages through intact.
func TestGRPCTamperReaderEditsAndDrops(t *testing.T) {
	var stream bytes.Buffer
	stream.Write(frameGRPC([]byte("keep")))
	stream.Write(frameGRPC([]byte("drop")))
	stream.Write(frameGRPC([]byte("edit")))

	r := NewGRPCTamperReader(&stream, func(m GRPCMessage) ([]byte, bool) {
		switch string(m.Data) {
		case "drop":
			return nil, true
		case "edit":
			return []byte("EDITED"), false
		default:
			return nil, false
		}
	})
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	fr := NewGRPCFramer(bytes.NewReader(out), func(m GRPCMessage) {
		got = append(got, string(m.Data))
	})
	if _, err := io.Copy(io.Discard, fr); err != nil {
		t.Fatalf("read framed output: %v", err)
	}
	if len(got) != 2 || got[0] != "keep" || got[1] != "EDITED" {
		t.Errorf("re-framed messages = %v, want [keep EDITED]", got)
	}
}

func TestGRPCFrameCodecPreservesOrderAndCompression(t *testing.T) {
	want := []GRPCMessage{
		{Data: []byte("first")},
		{Compressed: true, Data: []byte("compressed-representation")},
		{Data: []byte{}},
	}
	wire, err := EncodeGRPCFrames(want)
	if err != nil {
		t.Fatalf("EncodeGRPCFrames: %v", err)
	}
	got, err := DecodeGRPCFrames(wire)
	if err != nil {
		t.Fatalf("DecodeGRPCFrames: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("decoded %d messages, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Compressed != want[i].Compressed || !bytes.Equal(got[i].Data, want[i].Data) {
			t.Errorf("message %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDecodeGRPCFramesRejectsUnsupportedRepresentation(t *testing.T) {
	if _, err := DecodeGRPCFrames([]byte{2, 0, 0, 0, 0}); err == nil {
		t.Fatal("expected invalid compression flag to fail")
	}
	if _, err := DecodeGRPCFrames([]byte{0, 0, 0, 0, 2, 1}); err == nil {
		t.Fatal("expected partial payload to fail")
	}
}

func TestProtoFieldSummary(t *testing.T) {
	// field #1, wire 2 (len), value "hi"; field #2, wire 0 (varint), value 5.
	msg := []byte{
		0x0A, 0x02, 'h', 'i', // field 1, wire 2 (1<<3|2), len 2
		0x10, 0x05, // field 2, wire 0 (2<<3|0), varint 5
	}
	got := ProtoFieldSummary(msg)
	want := "#1(len) #2(varint)"
	if got != want {
		t.Errorf("ProtoFieldSummary = %q, want %q", got, want)
	}
}

func TestProtoFieldSummaryRejectsOverflowingLength(t *testing.T) {
	// field #1, length-delimited, then a uint64 length that cannot fit in the
	// remaining input and would make the previous int arithmetic overflow.
	malformed := []byte{0x0A, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x7F}
	if got := ProtoFieldSummary(malformed); got != "" {
		t.Fatalf("ProtoFieldSummary(%x) = %q, want empty summary", malformed, got)
	}
}

func TestGRPCTamperReaderRejectsInvalidCompressionFlag(t *testing.T) {
	wire := []byte{2, 0, 0, 0, 0}
	out, err := io.ReadAll(NewGRPCTamperReader(bytes.NewReader(wire), func(GRPCMessage) ([]byte, bool) {
		t.Fatal("transform received an invalid frame")
		return nil, false
	}))
	if err == nil {
		t.Fatal("invalid compression flag was normalized and forwarded")
	}
	if len(out) != 0 {
		t.Fatalf("invalid frame was partially forwarded: %x", out)
	}
}

func TestGRPCObserversRejectIncompleteOversizedFrameWithoutRetention(t *testing.T) {
	wire := []byte{0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(wire[1:], uint32(capture.MaxFrameBytes+1))

	var observed int
	var rejected error
	reader := NewGRPCFramerWithError(bytes.NewReader(wire), func(GRPCMessage) {
		observed++
	}, func(err error) {
		rejected = err
	})
	if _, err := io.ReadAll(reader); err != nil {
		t.Fatalf("pass-through observer changed stream outcome: %v", err)
	}
	if observed != 0 {
		t.Fatalf("observed %d messages from an incomplete oversized frame", observed)
	}
	if rejected == nil {
		t.Fatal("oversized declared frame was not rejected")
	}

	_, err := io.ReadAll(NewGRPCTamperReader(bytes.NewReader(wire), func(GRPCMessage) ([]byte, bool) {
		t.Fatal("transform received an oversized frame")
		return nil, false
	}))
	if err == nil {
		t.Fatal("tamper reader accepted an incomplete oversized frame")
	}
}

func TestGRPCTamperReaderTurnsAHookPanicIntoAnError(t *testing.T) {
	var wire bytes.Buffer
	if err := writeGRPCFrame(&wire, GRPCMessage{Data: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	_, err := io.ReadAll(NewGRPCTamperReader(&wire, func(GRPCMessage) ([]byte, bool) {
		panic("hook bug")
	}))
	if err == nil || !strings.Contains(err.Error(), "hook bug") {
		t.Fatalf("read error = %v, want the hook panic as an error", err)
	}
}

func TestGRPCTamperReaderRelaysOversizedMessagesUnchanged(t *testing.T) {
	// writeGRPCFrame refuses oversized messages, so frame this one by hand.
	var wire bytes.Buffer
	big := GRPCMessage{Data: bytes.Repeat([]byte("b"), capture.MaxFrameBytes+1)}
	header := []byte{0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(header[1:], uint32(len(big.Data)))
	wire.Write(header)
	wire.Write(big.Data)
	if err := writeGRPCFrame(&wire, GRPCMessage{Data: []byte("small")}); err != nil {
		t.Fatal(err)
	}
	original := append([]byte(nil), wire.Bytes()...)

	out, err := io.ReadAll(NewGRPCTamperReader(&wire, func(m GRPCMessage) ([]byte, bool) {
		if string(m.Data) != "small" {
			t.Fatalf("transform received a %d-byte message", len(m.Data))
		}
		return []byte("SMALL"), false
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := append(original[:5+len(big.Data)], 0, 0, 0, 0, 5)
	want = append(want, "SMALL"...)
	if !bytes.Equal(out, want) {
		t.Fatal("oversized message was not relayed unchanged ahead of the edited one")
	}
}
