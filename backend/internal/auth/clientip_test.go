package auth

import (
	"net/http"
	"testing"
)

func TestClientIPIgnoresSpoofedHeadersFromUntrustedPeer(t *testing.T) {
	SetTrustedProxies(nil)
	req := &http.Request{RemoteAddr: "203.0.113.9:1234", Header: make(http.Header)}
	req.Header.Set("X-Forwarded-For", "198.51.100.10")
	req.Header.Set("X-Real-IP", "198.51.100.11")
	if got := ClientIP(req); got != "203.0.113.9" {
		t.Fatalf("got %s", got)
	}
}

func TestClientIPUsesForwardedAddressFromTrustedProxy(t *testing.T) {
	SetTrustedProxies([]string{"172.16.0.0/12"})
	req := &http.Request{RemoteAddr: "172.18.0.4:443", Header: make(http.Header)}
	req.Header.Set("X-Real-IP", "203.0.113.20")
	if got := ClientIP(req); got != "203.0.113.20" {
		t.Fatalf("got %s", got)
	}

	req = &http.Request{RemoteAddr: "172.18.0.4:443", Header: make(http.Header)}
	req.Header.Set("X-Forwarded-For", "198.51.100.10, 203.0.113.30")
	if got := ClientIP(req); got != "203.0.113.30" {
		t.Fatalf("rightmost client ip got %s", got)
	}
}
