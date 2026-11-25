package httpapi

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// proxyAddr is the nginx address on halufka-net (REQ-052).
var proxyAddr = netip.MustParseAddr("172.28.0.10")

// testRequest builds a request as the server sees it: remote is RemoteAddr,
// secure marks a TLS connection, host is the Host header.
func testRequest(t *testing.T, remote string, secure bool, host string, hdr map[string]string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remote
	r.Host = host
	if secure {
		r.TLS = &tls.ConnectionState{}
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	return r
}

func TestClientIP(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted netip.Addr
		remote  string
		hdr     map[string]string
		want    netip.Addr
	}{
		{
			name:    "trusted proxy: X-Real-IP is the client",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			hdr:  map[string]string{"X-Real-IP": "203.0.113.7"},
			want: netip.MustParseAddr("203.0.113.7"),
		},
		{
			name:    "trusted proxy: IPv6 X-Real-IP",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			hdr:  map[string]string{"X-Real-IP": "2001:db8::7"},
			want: netip.MustParseAddr("2001:db8::7"),
		},
		{
			name:    "trusted proxy: IPv4-mapped X-Real-IP is normalised",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			hdr:  map[string]string{"X-Real-IP": "::ffff:203.0.113.7"},
			want: netip.MustParseAddr("203.0.113.7"),
		},
		{
			name:    "trusted proxy: X-Real-IP surrounding spaces are trimmed",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			hdr:  map[string]string{"X-Real-IP": "  203.0.113.7 "},
			want: netip.MustParseAddr("203.0.113.7"),
		},
		{
			name:    "trusted proxy: no X-Real-IP falls back to the proxy address",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			want: proxyAddr,
		},
		{
			name:    "trusted proxy: invalid X-Real-IP falls back to the proxy address",
			trusted: proxyAddr, remote: "172.28.0.10:50000",
			hdr:  map[string]string{"X-Real-IP": "not-an-ip"},
			want: proxyAddr,
		},
		{
			name:    "untrusted peer: X-Real-IP ignored",
			trusted: proxyAddr, remote: "203.0.113.9:4000",
			hdr:  map[string]string{"X-Real-IP": "198.51.100.1"},
			want: netip.MustParseAddr("203.0.113.9"),
		},
		{
			name:    "no proxy configured: X-Real-IP ignored even from the proxy address",
			trusted: netip.Addr{}, remote: "172.28.0.10:4000",
			hdr:  map[string]string{"X-Real-IP": "198.51.100.1"},
			want: proxyAddr,
		},
		{
			name:    "IPv4-mapped trusted proxy peer is recognised",
			trusted: proxyAddr, remote: "[::ffff:172.28.0.10]:50000",
			hdr:  map[string]string{"X-Real-IP": "203.0.113.7"},
			want: netip.MustParseAddr("203.0.113.7"),
		},
		{
			name:    "RemoteAddr without a port",
			trusted: netip.Addr{}, remote: "192.0.2.1",
			want: netip.MustParseAddr("192.0.2.1"),
		},
		{
			name:    "IPv6 RemoteAddr with port",
			trusted: netip.Addr{}, remote: "[2001:db8::1]:443",
			want: netip.MustParseAddr("2001:db8::1"),
		},
		{
			name:    "IPv6 RemoteAddr without a port",
			trusted: netip.Addr{}, remote: "[2001:db8::1]",
			want: netip.MustParseAddr("2001:db8::1"),
		},
		{
			name:    "IPv4-mapped RemoteAddr is normalised",
			trusted: netip.Addr{}, remote: "[::ffff:192.0.2.1]:443",
			want: netip.MustParseAddr("192.0.2.1"),
		},
		{
			name:    "unparsable RemoteAddr gives the zero address",
			trusted: netip.Addr{}, remote: "bogus",
			hdr:  map[string]string{"X-Real-IP": "198.51.100.1"},
			want: netip.Addr{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := testRequest(t, tt.remote, false, "api:8080", tt.hdr)
			if got := clientIP(r, tt.trusted); got != tt.want {
				t.Fatalf("clientIP = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRequestScheme(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted netip.Addr
		secure  bool
		remote  string
		hdr     map[string]string
		want    string
	}{
		{"plain connection is http", netip.Addr{}, false, "192.0.2.1:1", nil, "http"},
		{"TLS connection is https", netip.Addr{}, true, "192.0.2.1:1", nil, "https"},
		{
			name:    "untrusted peer: X-Forwarded-Proto ignored",
			trusted: proxyAddr, remote: "192.0.2.1:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "https"},
			want: "http",
		},
		{
			name:    "no proxy configured: X-Forwarded-Proto ignored",
			trusted: netip.Addr{}, remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "https"},
			want: "http",
		},
		{
			name:    "trusted proxy: forwarded https",
			trusted: proxyAddr, remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "https"},
			want: "https",
		},
		{
			name:    "trusted proxy: forwarded value is trimmed and lower-cased",
			trusted: proxyAddr, remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": " HTTPS "},
			want: "https",
		},
		{
			name:    "trusted proxy: forwarded http wins over a TLS connection",
			trusted: proxyAddr, secure: true, remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "http"},
			want: "http",
		},
		{
			name:    "trusted proxy: missing forwarded proto gives no scheme",
			trusted: proxyAddr, remote: "172.28.0.10:1",
			want: "",
		},
		{
			name:    "trusted proxy: unknown forwarded proto gives no scheme",
			trusted: proxyAddr, remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "ftp"},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := testRequest(t, tt.remote, tt.secure, "api:8080", tt.hdr)
			if got := requestScheme(r, tt.trusted); got != tt.want {
				t.Fatalf("requestScheme = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequestHost(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted netip.Addr
		host    string
		remote  string
		hdr     map[string]string
		want    string
	}{
		{
			name:    "untrusted connection: Host header used",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			want: "localhost:3000",
		},
		{
			name:    "untrusted peer: X-Forwarded-Host ignored",
			trusted: proxyAddr, host: "api:8080", remote: "192.0.2.1:1",
			hdr:  map[string]string{"X-Forwarded-Host": "app.example.test:3443"},
			want: "api:8080",
		},
		{
			name:    "trusted proxy: X-Forwarded-Host used",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Host": "localhost:3443"},
			want: "localhost:3443",
		},
		{
			name:    "trusted proxy: X-Forwarded-Host surrounding spaces are trimmed",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Host": " localhost:3443 "},
			want: "localhost:3443",
		},
		{
			name:    "trusted proxy: missing X-Forwarded-Host gives no host",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:1",
			want: "",
		},
		{
			name:    "untrusted connection: empty Host gives no host",
			trusted: netip.Addr{}, host: "", remote: "192.0.2.1:1",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := testRequest(t, tt.remote, false, tt.host, tt.hdr)
			if got := requestHost(r, tt.trusted); got != tt.want {
				t.Fatalf("requestHost = %q, want %q", got, tt.want)
			}
		})
	}
}
