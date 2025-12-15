package http

import (
	"net"
	"net/http"
	"strings"
)

// IPWhitelist is a middleware that checks if the request IP is in the whitelist
type IPWhitelist struct {
	allowedIPs   map[string]bool
	allowedCIDRs []*net.IPNet
}

// NewIPWhitelist creates a new IP whitelist middleware
//
// Example:
//
//	whitelist := middleware.NewIPWhitelist([]string{
//	    "127.0.0.1",
//	    "192.168.1.0/24",
//	})
//	http.Handle("/admin", whitelist.Handler(adminHandler))
func NewIPWhitelist(allowed []string) *IPWhitelist {
	wl := &IPWhitelist{
		allowedIPs: make(map[string]bool),
	}

	for _, ip := range allowed {
		// Check if it's a CIDR notation
		if strings.Contains(ip, "/") {
			_, ipNet, err := net.ParseCIDR(ip)
			if err == nil {
				wl.allowedCIDRs = append(wl.allowedCIDRs, ipNet)
			}
		} else {
			wl.allowedIPs[ip] = true
		}
	}

	return wl
}

// Handler wraps an http.Handler with IP whitelist checking
func (wl *IPWhitelist) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)

		if !wl.isAllowed(ip) {
			http.Error(w, "Forbidden: IP not allowed", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// HandlerFunc wraps an http.HandlerFunc with IP whitelist checking
func (wl *IPWhitelist) HandlerFunc(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)

		if !wl.isAllowed(ip) {
			http.Error(w, "Forbidden: IP not allowed", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

// isAllowed checks if an IP is in the whitelist
func (wl *IPWhitelist) isAllowed(ip string) bool {
	// Check exact match
	if wl.allowedIPs[ip] {
		return true
	}

	// Check CIDR ranges
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	for _, ipNet := range wl.allowedCIDRs {
		if ipNet.Contains(parsedIP) {
			return true
		}
	}

	return false
}

// getClientIP extracts the real client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return ip
}

// Add adds an IP or CIDR to the whitelist
func (wl *IPWhitelist) Add(ip string) error {
	if strings.Contains(ip, "/") {
		_, ipNet, err := net.ParseCIDR(ip)
		if err != nil {
			return err
		}
		wl.allowedCIDRs = append(wl.allowedCIDRs, ipNet)
	} else {
		wl.allowedIPs[ip] = true
	}
	return nil
}

// Remove removes an IP from the whitelist
func (wl *IPWhitelist) Remove(ip string) {
	delete(wl.allowedIPs, ip)
}
