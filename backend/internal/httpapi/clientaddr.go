package httpapi

import (
	"net/http"
	"net/netip"
	"strings"
)

const (
	headerRealIP         = "X-Real-IP"
	headerForwardedProto = "X-Forwarded-Proto"
	headerForwardedHost  = "X-Forwarded-Host"
)

// clientIP returns the address that the rate limit counts. On a connection
// from the trusted proxy it is X-Real-IP, when that is a valid address, and
// otherwise the connecting address. Any other connection uses the connecting
// address and ignores X-Real-IP. It returns the zero address when RemoteAddr
// cannot be parsed.
func clientIP(r *http.Request, trusted netip.Addr) netip.Addr {
	peer := peerAddr(r)
	if !trustedPeer(peer, trusted) {
		return peer
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(headerRealIP)))
	if err != nil {
		return peer
	}
	return normalizeAddr(ip)
}

// requestScheme returns the scheme the browser used: "http" or "https". On a
// connection from the trusted proxy it is X-Forwarded-Proto, and "" when that
// header is missing or names no known scheme. Any other connection uses its
// own TLS state.
func requestScheme(r *http.Request, trusted netip.Addr) string {
	if !trustedPeer(peerAddr(r), trusted) {
		if r.TLS != nil {
			return "https"
		}
		return "http"
	}
	switch s := strings.ToLower(strings.TrimSpace(r.Header.Get(headerForwardedProto))); s {
	case "http", "https":
		return s
	}
	return ""
}

// requestHost returns the host, with port, that the browser sent the request
// to. On a connection from the trusted proxy it is X-Forwarded-Host, and ""
// when that header is missing. Any other connection uses the Host header.
func requestHost(r *http.Request, trusted netip.Addr) string {
	if !trustedPeer(peerAddr(r), trusted) {
		return r.Host
	}
	return strings.TrimSpace(r.Header.Get(headerForwardedHost))
}

// peerAddr returns the connecting address from RemoteAddr, which may carry a
// port or may not. It returns the zero address when RemoteAddr is not an IP.
func peerAddr(r *http.Request) netip.Addr {
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		return normalizeAddr(ap.Addr())
	}
	host := strings.TrimSuffix(strings.TrimPrefix(r.RemoteAddr, "["), "]")
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return normalizeAddr(addr)
}

// trustedPeer reports whether peer is the trusted proxy. The zero trusted
// address trusts nothing, and neither does an unparsed peer.
func trustedPeer(peer, trusted netip.Addr) bool {
	return trusted.IsValid() && peer.IsValid() && peer == normalizeAddr(trusted)
}

// normalizeAddr maps IPv4-mapped IPv6 to IPv4 and drops any IPv6 zone, so that
// one host has one address value.
func normalizeAddr(a netip.Addr) netip.Addr {
	return a.Unmap().WithZone("")
}
