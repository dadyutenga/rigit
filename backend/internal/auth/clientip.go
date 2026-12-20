package auth

import (
	"net"
	"net/http"
	"strconv"
	"strings"
)

var trustedProxies []*net.IPNet

func SetTrustedProxies(cidrs []string) {
	trustedProxies = nil
	for _, raw := range cidrs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if !strings.Contains(raw, "/") {
			if ip := net.ParseIP(raw); ip != nil {
				bits := 32
				if ip.To4() == nil {
					bits = 128
				}
				raw = ip.String() + "/" + strconv.Itoa(bits)
			}
		}
		_, network, err := net.ParseCIDR(raw)
		if err == nil {
			trustedProxies = append(trustedProxies, network)
		}
	}
}

func ClientIP(r *http.Request) string {
	remote := remoteHost(r.RemoteAddr)
	if !proxyTrusted(remote) {
		return remote
	}
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			if ip := parseIP(parts[i]); ip != "" && !proxyTrusted(ip) {
				return ip
			}
		}
	}
	if realIP := parseIP(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	return remote
}

func remoteHost(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

func proxyTrusted(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, network := range trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func parseIP(value string) string {
	value = strings.TrimSpace(value)
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	ip := net.ParseIP(value)
	if ip == nil {
		return ""
	}
	return ip.String()
}
