package protocol

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/citizen-123/cli-capture/internal/capture"
)

// wsSession funnels every write to a WebSocket connection through a per-peer
// mutex, so the two pump goroutines and any injected frame never interleave and
// corrupt the stream. It satisfies the capture Injector interface.
type wsSession struct {
	client, server *bufio.ReadWriter
	cmu, smu       sync.Mutex
	flow           *capture.Flow
	touch          func()
	closes         atomic.Int32 // Close frames forwarded, one per direction
	cfrag, sfrag   bool         // a fragmented message toward that peer is unfinished; guarded by its mutex
}

var errWSMidMessage = errors.New("cannot start a WebSocket message inside a fragmented one")

// writeFrame records a delivered data frame before releasing its destination's
// write lock. Notifications run afterward so observers can safely inject. A
// frame too large to parse passes its payload as wire, which is copied after b.
func (s *wsSession) writeFrame(dir capture.Direction, b []byte, wire io.Reader, wireLen uint64, msg *capture.Message) error {
	dst, mu, frag := s.server, &s.smu, &s.sfrag
	if dir == capture.ServerToClient {
		dst, mu, frag = s.client, &s.cmu, &s.cfrag
	}
	mu.Lock()
	// RFC 6455 allows only control frames between the fragments of a message.
	opcode, fin := b[0]&0x0f, b[0]&0x80 != 0
	if *frag && (opcode == opText || opcode == opBinary) {
		mu.Unlock()
		return errWSMidMessage
	}
	if !isWSControl(opcode) {
		*frag = !fin
	}
	n, err := dst.Write(b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	if err == nil && wire != nil {
		var copied int64
		copied, err = io.Copy(dst, wire)
		if err == nil && uint64(copied) != wireLen {
			err = io.ErrUnexpectedEOF
		}
	}
	if err == nil {
		err = dst.Flush()
	}
	if err == nil && msg != nil {
		s.flow.AddMessage(msg)
	}
	mu.Unlock()
	if err == nil && msg != nil && s.touch != nil {
		s.touch()
	}
	return err
}

// Inject writes a new frame into the live session. Client→server frames are
// masked like a real client's frames, while server→client frames are unmasked.
func (s *wsSession) Inject(dir capture.Direction, opcode byte, payload []byte) error {
	if len(payload) > capture.MaxFrameBytes {
		return fmt.Errorf("WebSocket frame exceeds %d-byte limit", capture.MaxFrameBytes)
	}
	if !validWSOpcode(opcode) || opcode == opContinuation {
		return fmt.Errorf("invalid injectable WebSocket opcode %#x", opcode)
	}
	if isWSControl(opcode) && len(payload) > 125 {
		return fmt.Errorf("oversized injectable WebSocket control frame")
	}
	// Copy the payload so the caller cannot change the captured frame later.
	fr := &wsFrame{Fin: true, Opcode: opcode, Payload: bytes.Clone(payload)}
	if dir == capture.ClientToServer {
		fr.Masked = true
		if _, err := rand.Read(fr.MaskKey[:]); err != nil {
			return err
		}
	}
	msg := wsMessage(dir, opcode, fr.Payload)
	msg.Meta["injected"] = "true"
	return s.writeFrame(dir, fr.encode(), nil, 0, msg)
}

func wsMessage(dir capture.Direction, opcode byte, payload []byte) *capture.Message {
	return &capture.Message{
		Direction: dir,
		Timestamp: time.Now(),
		Summary:   dir.String() + " ws:" + wsOpcodeName(opcode) + " " + humanBytes(len(payload)),
		Body:      payload,
		Raw:       payload,
		Meta:      map[string]string{"opcode": wsOpcodeName(opcode)},
	}
}

// isWebSocketUpgrade reports whether an HTTP request is a WebSocket handshake.
// WebSocket is an HTTP/1.1 upgrade, so this is detected inside the HTTP handler
// rather than by the protocol registry (the 16-byte Detect peek can't see the
// Upgrade header).
func isWebSocketUpgrade(req *http.Request) bool {
	return strings.EqualFold(req.Header.Get("Upgrade"), "websocket") &&
		headerHasToken(req.Header, "Connection", "upgrade")
}

func headerHasToken(h http.Header, key, token string) bool {
	for _, v := range h.Values(key) {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

// handleWebSocket relays the upgrade handshake, then pumps frames both ways,
// recording data frames and offering client→server frames to the tamper hook.
// Called from HTTP1 handling when the request is an upgrade.
func handleWebSocket(
	f *capture.Flow,
	req *http.Request,
	client, server *bufio.ReadWriter,
	tamper Tamperer,
	touch func(),
	closeUpgradeConnections func(),
) error {
	f.Mutate(func() {
		f.Protocol = capture.ProtoWebSocket
	})
	defer cancelPendingPauses(tamper, f)
	touch()

	// Refuse compression so frames remain plaintext, readable, and editable.
	// Without this, a negotiated permessage-deflate would gzip every payload.
	req.Header.Del("Sec-WebSocket-Extensions")

	if err := req.Write(server); err != nil {
		return err
	}
	if err := server.Flush(); err != nil {
		return err
	}

	handshake, err := boundedHTTP1Head(server.Reader)
	if err != nil {
		return failHTTP1Response(f, err, touch)
	}
	statusLine := string(handshake[:bytes.IndexByte(handshake, '\n')+1])
	if parseStatusCode(statusLine) != http.StatusSwitchingProtocols {
		return relayWebSocketRejection(f, req, handshake, server, client, touch)
	}
	if _, err := client.Write(handshake); err != nil {
		return failHTTP1Response(f, err, touch)
	}
	if err := client.Flush(); err != nil {
		return failHTTP1Response(f, err, touch)
	}

	session := &wsSession{client: client, server: server, flow: f, touch: touch}
	// Register the live session for frame injection if the tamper supports it.
	if reg, ok := tamper.(capture.SessionRegistrar); ok {
		reg.RegisterSession(f.ID, session)
		defer reg.UnregisterSession(f.ID)
	}

	results := make(chan error, 2)
	// Tamper hooks run inside the pumps, so a panic there must not escape.
	go func() {
		results <- Guard(func() error { return pumpWS(session, client, f, capture.ClientToServer, tamper, touch) })
	}()
	go func() {
		results <- Guard(func() error { return pumpWS(session, server, f, capture.ServerToClient, tamper, touch) })
	}()

	first := <-results
	cancelPendingPauses(tamper, f)
	if closeUpgradeConnections != nil {
		// An upgraded connection ends when either peer closes or its parser
		// fails. Interrupt the opposite pump so it cannot keep the Flow active
		// after an invalid frame or an upstream error.
		closeUpgradeConnections()
	}
	second := <-results
	if first != nil {
		f.Mutate(func() {
			f.Status = capture.StatusError
			f.Err = first
		})
		touch()
		return first
	}
	if second != nil && closeUpgradeConnections == nil {
		f.Mutate(func() {
			f.Status = capture.StatusError
			f.Err = second
		})
		touch()
		return second
	}

	f.Mutate(func() {
		if f.Status == capture.StatusActive || f.Status == capture.StatusPending {
			f.Status = capture.StatusComplete
		}
	})
	touch()
	return nil
}

func relayWebSocketRejection(
	f *capture.Flow,
	req *http.Request,
	handshake []byte,
	server, client *bufio.ReadWriter,
	touch func(),
) error {
	responseReader := bufio.NewReader(io.MultiReader(bytes.NewReader(handshake), server.Reader))
	resp, err := http.ReadResponse(responseReader, req)
	if err != nil {
		return failHTTP1Response(f, err, touch)
	}
	server.Reader = responseReader

	rawResp, body, unavailable, err := captureHTTP1Response(resp)
	if err != nil {
		return failHTTP1Response(f, err, touch)
	}
	respMsg := &capture.Message{
		Direction: capture.ServerToClient,
		Timestamp: time.Now(),
		Summary:   fmt.Sprintf("%s (%d bytes)", resp.Status, len(body)),
		Headers:   resp.Header,
		Raw:       rawResp,
		Meta:      map[string]string{"status": resp.Status},
	}
	if unavailable {
		respMsg.Truncated = true
		respMsg.Meta[BodyRepresentationMeta] = BodyRepresentationUnavailable
	} else {
		respMsg.Body = capture.DecodeContentEncoding(body, strings.Join(resp.Header.Values("Content-Encoding"), ","))
		respMsg.Summary = fmt.Sprintf("%s (%d bytes)", resp.Status, len(respMsg.Body))
	}
	f.Mutate(func() {
		f.Response = respMsg
	})
	touch()

	if unavailable {
		if err := resp.Write(client); err != nil {
			return failHTTP1Response(f, err, touch)
		}
	} else if _, err := client.Write(rawResp); err != nil {
		return failHTTP1Response(f, err, touch)
	}
	if err := client.Flush(); err != nil {
		return failHTTP1Response(f, err, touch)
	}

	f.Mutate(func() {
		f.Status = capture.StatusComplete
	})
	touch()
	return nil
}

// parseStatusCode pulls the numeric status code out of an HTTP status line.
func parseStatusCode(statusLine string) int {
	fields := strings.Fields(statusLine)
	if len(fields) < 2 {
		return 0
	}
	n := 0
	for _, r := range fields[1] {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// pumpWS reads frames from src and tampers data frames in their own direction,
// then forwards each frame to the opposite peer through the session's guarded
// writer. The flow records each data frame as it was received, including
// dropped or undeliverable frames. Control frames pass through untouched.
func pumpWS(s *wsSession, src *bufio.ReadWriter, f *capture.Flow, dir capture.Direction, tamper Tamperer, touch func()) error {
	for {
		fr, err := readWSFrame(src.Reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if dir == capture.ClientToServer && !fr.Masked {
			return fmt.Errorf("unmasked client WebSocket frame")
		}
		if dir == capture.ServerToClient && fr.Masked {
			return fmt.Errorf("masked server WebSocket frame")
		}
		if fr.Wire != nil {
			// Too large to parse or edit: relay it byte for byte, record its size.
			msg := wsMessage(dir, fr.Opcode, nil)
			msg.Summary = dir.String() + " ws:" + wsOpcodeName(fr.Opcode) + " " + humanBytes(int(fr.Length)) + " (not retained)"
			msg.Truncated = true
			msg.Meta[BodyRepresentationMeta] = BodyRepresentationUnavailable
			if err := s.writeFrame(dir, fr.header(fr.Length), fr.Wire, fr.Length, msg); err != nil {
				return err
			}
			continue
		}
		var msg *capture.Message
		if isWSData(fr.Opcode) {
			msg = wsMessage(dir, fr.Opcode, fr.Payload)
			if tamper != nil {
				hook := tamper.BeforeForward
				if dir == capture.ServerToClient {
					hook = tamper.BeforeDeliver
				}
				out, drop := hook(f, msg)
				if drop {
					f.AddMessage(msg)
					touch()
					continue
				}
				if out != nil {
					if len(out) > capture.MaxFrameBytes {
						return fmt.Errorf("edited WebSocket frame exceeds %d-byte limit", capture.MaxFrameBytes)
					}
					fr.Payload = out
				}
			}
		}
		// Record the frame with its write, not before a pause. An injection can
		// overtake a paused frame, so it must also come first in the history.
		if err := s.writeFrame(dir, fr.encode(), nil, 0, msg); err != nil {
			if msg != nil {
				f.AddMessage(msg)
				touch()
			}
			return err
		}
		// Keep pumping after the first Close so the peer's reply Close is
		// forwarded. Ending here would cut the connection mid-handshake.
		if fr.Opcode == opClose && s.closes.Add(1) == 2 {
			return nil
		}
	}
}
