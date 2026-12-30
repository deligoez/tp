package dashboard

import (
	"net"
	"slices"
	"strings"
)

// Access widens who the dashboard answers. The zero value is the default: a
// loopback bind that answers its own address and localhost.
type Access struct {
	// Listen is the IP address the server is bound to; empty means Host.
	Listen string
	// Hosts are extra names a request's Host may carry, such as mini.local.
	Hosts []string
}

// Exposed reports whether the bind leaves loopback.
func (a Access) Exposed() bool {
	ip := net.ParseIP(a.Listen)
	return ip != nil && !ip.IsLoopback()
}

// allows reports whether a request's Host may be served on port. The bound
// address and localhost need the port, and so does any IP literal once the
// bind is exposed: DNS rebinding needs a name, so an address is safe. A name
// in Hosts is served with any port or none, since a proxy sends its own.
func (a Access) allows(host, port string) bool {
	name, p, err := net.SplitHostPort(host)
	if err != nil {
		name, p = host, ""
	}
	if slices.ContainsFunc(a.Hosts, func(h string) bool { return strings.EqualFold(h, name) }) {
		return true
	}
	if p != port {
		return false
	}
	if name == Host || strings.EqualFold(name, "localhost") || (a.Listen != "" && name == a.Listen) {
		return true
	}
	return a.Exposed() && net.ParseIP(name) != nil
}
