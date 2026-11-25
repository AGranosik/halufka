package httpapi

import (
	"net/http"
	"net/netip"
	"strings"
)

// requestOrigin returns the origin the browser sent the request to, as
// "scheme://host[:port]". It returns "" when the scheme or the host is
// unknown, which is the case for a trusted proxy that sent no forwarded
// headers.
func requestOrigin(r *http.Request, trusted netip.Addr) string {
	scheme := requestScheme(r, trusted)
	host := requestHost(r, trusted)
	if scheme == "" || host == "" {
		return ""
	}
	return scheme + "://" + host
}

// sameOrigin reports whether an Origin header value equals the request's own
// origin (REQ-056). A missing Origin, or an unknown own origin, never matches.
// Scheme and host compare without regard to case, as origins do.
func sameOrigin(r *http.Request, trusted netip.Addr, origin string) bool {
	own := requestOrigin(r, trusted)
	return own != "" && origin != "" && strings.EqualFold(origin, own)
}
