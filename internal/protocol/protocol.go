// Package protocol turns raw connection bytes into captured Flow contents.
// Each application protocol is registered here as a Protocol handler. Adding a
// protocol requires one file and one Register call without modifying the proxy
// or the UI.
package protocol

import (
	"bufio"

	"github.com/citizen-123/cli-capture/internal/capture"
)

// Protocol parses one side of an intercepted connection. A Protocol first gets
// a chance to Detect whether it recognizes the stream, then Handle drives the
// bytes both ways, populating the Flow and forwarding upstream.
type Protocol interface {
	Name() capture.Protocol

	// Detect peeks at the first client bytes (without consuming them) and
	// reports whether this protocol should own the connection.
	Detect(peek []byte) bool

	// Handle manages the connection for the lifetime of the flow. It relays
	// traffic between client and server while parsing both directions into f,
	// calling touch() whenever f changes so the UI updates. It consults tamper
	// before forwarding each client→server message.
	Handle(f *capture.Flow, client, server *bufio.ReadWriter, tamper Tamperer, touch func()) error
}

// Tamperer is the hook provided by the intercept engine. Protocols call it
// around each message so interception can pause the flow and either edit or
// drop the bytes. Kept as a narrow interface so protocol code has no dependency
// on the intercept package.
type Tamperer interface {
	// BeforeForward is called with a client→server message before it is sent
	// upstream. It returns the (possibly edited) bytes to forward, or drop=true
	// to abort the message.
	BeforeForward(f *capture.Flow, msg *capture.Message) (out []byte, drop bool)

	// BeforeDeliver is called with a server→client message before it is
	// delivered to the client. It follows the same contract as BeforeForward in
	// the opposite direction, where drop=true withholds the response.
	BeforeDeliver(f *capture.Flow, msg *capture.Message) (out []byte, drop bool)

	// ShouldInterceptRequest / ShouldInterceptResponse report, without pausing,
	// whether a flow would be paused in that direction. Streaming transports
	// (HTTP/2) check these to choose between buffering a body for editing (only
	// when it will actually be intercepted) and streaming it through untouched.
	ShouldInterceptRequest(f *capture.Flow) bool
	ShouldInterceptResponse(f *capture.Flow) bool
}

// registry lists registered protocols in detection order.
var registry []Protocol

// Register adds a protocol to the detection chain.
func Register(p Protocol) { registry = append(registry, p) }

// Detect returns the first registered protocol that claims peek, falling back
// to the raw-TCP passthrough which always matches.
func Detect(peek []byte) Protocol {
	for _, p := range registry {
		if p.Detect(peek) {
			return p
		}
	}
	return rawTCP{}
}
