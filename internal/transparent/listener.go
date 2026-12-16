package transparent

import (
	"errors"
	"fmt"
	"net"
	"syscall"
)

// Handler processes one redirected connection given its original destination
// ("host:port"). Typically wired to HandleTransparent in the proxy package.
type Handler func(conn net.Conn, originalDst string)

// Listener accepts transparently redirected connections and resolves each one's
// original destination before dispatching.
type Listener struct {
	lns []net.Listener // the requested address first, then the other family
}

// ValidateListenAddress rejects transparent listeners not bound directly to
// 127.0.0.1 or ::1. The listener is fed by local
// netfilter REDIRECT rules; resolving a hostname before binding would permit
// its answer to change after validation.
func ValidateListenAddress(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("transparent listener address %q must be host:port: %w", addr, err)
	}
	// REDIRECT sends local traffic to 127.0.0.1 or ::1 only, never to another
	// loopback alias, so a listener elsewhere would leave that port free.
	ip := net.ParseIP(host)
	if ip == nil || (!ip.Equal(net.IPv4(127, 0, 0, 1)) && !ip.Equal(net.IPv6loopback)) {
		return fmt.Errorf("transparent listener address %q must be 127.0.0.1 or [::1]", addr)
	}
	return nil
}

// Listen binds the transparent-proxy socket on addr and on the same port of
// the other loopback family. The redirect rules cover IPv4 and IPv6, and the
// kernel sends each family to its own loopback address. Without the second
// socket, another local user could bind that port and receive the target's
// traffic, so Listen fails if the port is taken. A host without that family
// skips it, because no traffic of that family can arrive.
func Listen(addr string) (*Listener, error) {
	if err := ValidateListenAddress(addr); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	l := &Listener{lns: []net.Listener{ln}}
	bound := ln.Addr().(*net.TCPAddr)
	other := net.IPv6loopback
	if bound.IP.To4() == nil {
		other = net.IPv4(127, 0, 0, 1)
	}
	second, err := net.ListenTCP("tcp", &net.TCPAddr{IP: other, Port: bound.Port})
	switch {
	case err == nil:
		l.lns = append(l.lns, second)
	case errors.Is(err, syscall.EADDRNOTAVAIL) || errors.Is(err, syscall.EAFNOSUPPORT):
	default:
		_ = ln.Close()
		return nil, fmt.Errorf("transparent: bind port %d on %s too: %w", bound.Port, other, err)
	}
	return l, nil
}

func (l *Listener) Addr() string { return l.lns[0].Addr().String() }

func (l *Listener) Close() error {
	var errs []error
	for _, ln := range l.lns {
		errs = append(errs, ln.Close())
	}
	return errors.Join(errs...)
}

// Serve accepts connections until the listener is closed, dispatching each to h
// with its recovered original destination. Connections without SO_ORIGINAL_DST
// (that is, not actually redirected) are dropped.
func (l *Listener) Serve(h Handler) {
	for _, ln := range l.lns[1:] {
		go serve(ln, h)
	}
	serve(l.lns[0], h)
}

func serve(ln net.Listener, h Handler) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			tcp, ok := c.(*net.TCPConn)
			if !ok {
				_ = c.Close()
				return
			}
			dst, err := OriginalDst(tcp)
			if err != nil {
				_ = c.Close()
				return
			}
			h(c, dst)
		}(conn)
	}
}
