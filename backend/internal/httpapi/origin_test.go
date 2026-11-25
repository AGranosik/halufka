package httpapi

import (
	"net/netip"
	"testing"
)

func TestRequestOrigin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted netip.Addr
		secure  bool
		host    string
		remote  string
		hdr     map[string]string
		want    string
	}{
		{"plain http with port", netip.Addr{}, false, "localhost:3000", "192.0.2.1:1", nil, "http://localhost:3000"},
		{"https without port", netip.Addr{}, true, "example.test", "192.0.2.1:1", nil, "https://example.test"},
		{
			name:    "trusted proxy: forwarded scheme and host",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "app.example.test:3443"},
			want: "https://app.example.test:3443",
		},
		{
			name:    "trusted proxy: no forwarded scheme gives no origin",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:1",
			hdr:  map[string]string{"X-Forwarded-Host": "app.example.test:3443"},
			want: "",
		},
		{
			name:    "untrusted connection: empty host gives no origin",
			trusted: netip.Addr{}, host: "", remote: "192.0.2.1:1",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := testRequest(t, tt.remote, tt.secure, tt.host, tt.hdr)
			if got := requestOrigin(r, tt.trusted); got != tt.want {
				t.Fatalf("requestOrigin = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSameOrigin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted netip.Addr
		secure  bool
		host    string
		remote  string
		hdr     map[string]string
		origin  string
		want    bool
	}{
		{
			name:    "plain match",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "http://localhost:3000", want: true,
		},
		{
			name:    "https match",
			trusted: netip.Addr{}, secure: true, host: "example.test", remote: "192.0.2.1:1",
			origin: "https://example.test", want: true,
		},
		{
			name:    "IPv6 host match",
			trusted: netip.Addr{}, host: "[::1]:3000", remote: "192.0.2.1:1",
			origin: "http://[::1]:3000", want: true,
		},
		{
			name:    "scheme differs",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "https://localhost:3000", want: false,
		},
		{
			name:    "port differs",
			trusted: netip.Addr{}, host: "localhost:3001", remote: "192.0.2.1:1",
			origin: "http://localhost:3000", want: false,
		},
		{
			name:    "port missing from origin",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "http://localhost", want: false,
		},
		{
			name:    "other host",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "http://evil.test", want: false,
		},
		{
			name:    "trailing slash is not an origin",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "http://localhost:3000/", want: false,
		},
		{
			name:    "null origin",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "null", want: false,
		},
		{
			name:    "missing origin",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "", want: false,
		},
		{
			name:    "scheme and host compare case-insensitively",
			trusted: netip.Addr{}, host: "localhost:3000", remote: "192.0.2.1:1",
			origin: "HTTP://LOCALHOST:3000", want: true,
		},
		{
			name:    "empty host never matches an empty origin",
			trusted: netip.Addr{}, host: "", remote: "192.0.2.1:1",
			origin: "", want: false,
		},
		{
			name:    "trusted proxy: forwarded origin matches",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:5000",
			hdr:    map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "app.example.test:3443"},
			origin: "https://app.example.test:3443", want: true,
		},
		{
			name:    "trusted proxy: internal origin refused",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:5000",
			hdr:    map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "app.example.test:3443"},
			origin: "http://api:8080", want: false,
		},
		{
			name:    "trusted proxy: missing forwarded headers never match",
			trusted: proxyAddr, host: "api:8080", remote: "172.28.0.10:5000",
			origin: "http://api:8080", want: false,
		},
		{
			name:    "untrusted peer: forwarded headers ignored",
			trusted: proxyAddr, host: "localhost:3000", remote: "192.0.2.1:1",
			hdr:    map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "evil.test"},
			origin: "https://evil.test", want: false,
		},
		{
			name:    "untrusted peer: own Host still matches",
			trusted: proxyAddr, host: "localhost:3000", remote: "192.0.2.1:1",
			hdr:    map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "evil.test"},
			origin: "http://localhost:3000", want: true,
		},
		{
			name:    "no proxy configured: forwarded headers ignored",
			trusted: netip.Addr{}, host: "api:8080", remote: "172.28.0.10:5000",
			hdr:    map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "app.example.test:3443"},
			origin: "https://app.example.test:3443", want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := testRequest(t, tt.remote, tt.secure, tt.host, tt.hdr)
			if got := sameOrigin(r, tt.trusted, tt.origin); got != tt.want {
				t.Fatalf("sameOrigin(%q) = %v, want %v", tt.origin, got, tt.want)
			}
		})
	}
}
