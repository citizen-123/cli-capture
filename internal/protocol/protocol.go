// Package protocol turns raw connection bytes into captured Flow contents.
// Each application protocol is registered here as a Protocol handler. Adding a
// protocol requires one file and one Register call without modifying the proxy
// or the UI.
package protocol

import (
	"bufio"
	"context"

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

// ContextualTamperer is an optional extension for transports whose stream
// lifetime is represented by a context. It lets an intercept wait end
// when that stream is canceled without coupling protocol code to intercept.
type ContextualTamperer interface {
	BeforeForwardContext(context.Context, *capture.Flow, *capture.Message) (out []byte, drop bool)
	BeforeDeliverContext(context.Context, *capture.Flow, *capture.Message) (out []byte, drop bool)
}

// BeforeForwardContext calls the context-aware hook when available and
// otherwise preserves the base Tamperer behavior.
func BeforeForwardContext(ctx context.Context, tamper Tamperer, f *capture.Flow, msg *capture.Message) (out []byte, drop bool) {
	if contextual, ok := tamper.(ContextualTamperer); ok {
		return contextual.BeforeForwardContext(ctx, f, msg)
	}
	return tamper.BeforeForward(f, msg)
}

// BeforeDeliverContext calls the context-aware hook when available and
// otherwise preserves the base Tamperer behavior.
func BeforeDeliverContext(ctx context.Context, tamper Tamperer, f *capture.Flow, msg *capture.Message) (out []byte, drop bool) {
	if contextual, ok := tamper.(ContextualTamperer); ok {
		return contextual.BeforeDeliverContext(ctx, f, msg)
	}
	return tamper.BeforeDeliver(f, msg)
}

// pauseCanceler is optional so protocol handlers stay independent from the
// intercept package while still releasing waits when a transport closes.
type pauseCanceler interface {
	CancelFlow(*capture.Flow)
}

func cancelPendingPauses(t Tamperer, f *capture.Flow) {
	if c, ok := t.(pauseCanceler); ok {
		c.CancelFlow(f)
	}
}

// registry lists every known protocol, tried in registration order.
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
