package protocol

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"

	"github.com/citizen-123/cli-capture/internal/capture"

	"strings"
	"testing"
)

// TestFrameRoundTrip encodes then decodes frames across the three length
// encodings (7-bit, 16-bit, 64-bit) and both masking states, verifying the
// payload round-trips intact.
func TestFrameRoundTrip(t *testing.T) {
	cases := []struct {
		name    string
		masked  bool
		opcode  byte
		payload []byte
	}{
		{"short unmasked text", false, opText, []byte("hello")},
		{"short masked text", true, opText, []byte("hello")},
		{"16-bit length", true, opBinary, bytes.Repeat([]byte{0xAB}, 200)},
		{"64-bit length", false, opBinary, bytes.Repeat([]byte{0xCD}, 70000)},
		{"empty close", true, opClose, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := &wsFrame{Fin: true, Opcode: tc.opcode, Masked: tc.masked, MaskKey: [4]byte{1, 2, 3, 4}, Payload: tc.payload}
			r := bufio.NewReader(bytes.NewReader(in.encode()))
			out, err := readWSFrame(r)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if out.Opcode != tc.opcode || out.Fin != true || out.Masked != tc.masked {
				t.Errorf("header mismatch: got fin=%v op=%x masked=%v", out.Fin, out.Opcode, out.Masked)
			}
			if !bytes.Equal(out.Payload, tc.payload) {
				t.Errorf("payload mismatch: got %v want %v", out.Payload, tc.payload)
			}
		})
	}
}

// TestMaskIsInvolution: applying the mask twice yields the original bytes.
func TestMaskIsInvolution(t *testing.T) {
	key := [4]byte{0xDE, 0xAD, 0xBE, 0xEF}
	orig := []byte("the quick brown fox")
	buf := append([]byte(nil), orig...)
	wsMask(buf, key)
	if bytes.Equal(buf, orig) {
		t.Fatal("masking should change the bytes")
	}
	wsMask(buf, key)
	if !bytes.Equal(buf, orig) {
		t.Fatal("double mask should restore the bytes")
	}
}

func TestParseStatusCode(t *testing.T) {
	cases := map[string]int{
		"HTTP/1.1 101 Switching Protocols\r\n": 101,
		"HTTP/1.1 200 OK\r\n":                  200,
		"garbage":                              0,
	}
	for line, want := range cases {
		if got := parseStatusCode(line); got != want {
			t.Errorf("parseStatusCode(%q) = %d, want %d", strings.TrimSpace(line), got, want)
		}
	}
}

func TestReadWSFrameLeavesOversizedPayloadUnread(t *testing.T) {
	wire := make([]byte, 10)
	wire[0] = 0x80 | opBinary
	wire[1] = 127
	// A huge declared length must not allocate, so readWSFrame skips the payload.
	binary.BigEndian.PutUint64(wire[2:], 1<<62)

	fr, err := readWSFrame(bufio.NewReader(bytes.NewReader(wire)))
	if err != nil {
		t.Fatal(err)
	}
	if fr.Payload != nil || fr.Wire == nil || fr.Length != 1<<62 {
		t.Fatalf("frame payload=%d wire=%v length=%d, want an unread relay", len(fr.Payload), fr.Wire != nil, fr.Length)
	}
}

func TestPumpWSRelaysOversizedFramesUnchanged(t *testing.T) {
	big := &wsFrame{Fin: true, Opcode: opBinary, Masked: true, MaskKey: [4]byte{1, 2, 3, 4},
		Payload: bytes.Repeat([]byte("z"), capture.MaxFrameBytes+1)}
	small := &wsFrame{Fin: true, Opcode: opText, Masked: true, MaskKey: [4]byte{5, 6, 7, 8}, Payload: []byte("after")}
	var src, dst bytes.Buffer
	src.Write(big.encode())
	src.Write(small.encode())
	srcRW := bufio.NewReadWriter(bufio.NewReader(&src), bufio.NewWriter(io.Discard))
	dstRW := bufio.NewReadWriter(bufio.NewReader(&bytes.Buffer{}), bufio.NewWriter(&dst))
	flow := capture.NewFlow("c", "s:443")
	session := &wsSession{client: srcRW, server: dstRW, flow: flow}

	if err := pumpWS(session, srcRW, flow, capture.ClientToServer, nil, func() {}); err != nil {
		t.Fatal(err)
	}
	if want := append(big.encode(), small.encode()...); !bytes.Equal(dst.Bytes(), want) {
		t.Fatal("relayed bytes differ from the client's frames")
	}
	if len(flow.Messages) != 2 || !flow.Messages[0].Truncated || flow.Messages[0].Body != nil ||
		string(flow.Messages[1].Body) != "after" {
		t.Fatalf("recorded messages = %+v", flow.Messages)
	}
}

func TestReadWSFrameRejectsReservedFlags(t *testing.T) {
	if _, err := readWSFrame(bufio.NewReader(bytes.NewReader([]byte{0x80 | 0x40 | opText, 0}))); err == nil {
		t.Fatal("reserved WebSocket flag was accepted")
	}
}
