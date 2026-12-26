package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	for _, tc := range []struct{ name, remote, header, want string }{
		{"visitor through the proxy", "127.0.0.1:5000", "203.0.113.7", "203.0.113.7"},
		{"proxy over IPv6 loopback", "[::1]:5000", "203.0.113.7", "203.0.113.7"},
		{"loopback without the header", "127.0.0.1:5000", "", "127.0.0.1"},
		{"loopback with a junk header", "127.0.0.1:5000", "nope", "127.0.0.1"},
		{"direct client can't forge it", "192.168.1.50:5000", "203.0.113.7", "192.168.1.50"},
		{"IPv6 visitors share their /64", "127.0.0.1:5000", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"IPv4 mapped into IPv6", "[::ffff:192.168.1.50]:5000", "", "192.168.1.50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/auth/login", nil)
			r.RemoteAddr = tc.remote
			if tc.header != "" {
				r.Header.Set("CF-Connecting-IP", tc.header)
			}
			if got := clientIP(r); got != tc.want {
				t.Errorf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
