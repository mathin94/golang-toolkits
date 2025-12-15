package echo

import (
	"net"
	"sync"

	"github.com/labstack/echo/v4"
)

// IPWhitelist is IP whitelist middleware for Echo framework
type IPWhitelist struct {
	allowedIPs map[string]bool
	allowedNet []*net.IPNet
	mu         sync.RWMutex
}

// NewIPWhitelist creates a new IP whitelist middleware
//
// Example:
//
//	whitelist := echo.NewIPWhitelist([]string{"127.0.0.1", "192.168.1.0/24"})
//	e.Use(whitelist.Handler())
func NewIPWhitelist(ips []string) *IPWhitelist {
	wl := &IPWhitelist{
		allowedIPs: make(map[string]bool),
		allowedNet: make([]*net.IPNet, 0),
	}

	for _, ip := range ips {
		if _, ipNet, err := net.ParseCIDR(ip); err == nil {
			wl.allowedNet = append(wl.allowedNet, ipNet)
		} else {
			wl.allowedIPs[ip] = true
		}
	}

	return wl
}

// Handler returns Echo middleware handler
func (wl *IPWhitelist) Handler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()

			if !wl.isAllowed(ip) {
				return c.JSON(403, map[string]string{
					"error": "Access denied",
				})
			}

			return next(c)
		}
	}
}

// isAllowed checks if an IP is allowed
func (wl *IPWhitelist) isAllowed(ip string) bool {
	wl.mu.RLock()
	defer wl.mu.RUnlock()

	if wl.allowedIPs[ip] {
		return true
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	for _, ipNet := range wl.allowedNet {
		if ipNet.Contains(parsedIP) {
			return true
		}
	}

	return false
}

// Add adds an IP or CIDR to the whitelist
func (wl *IPWhitelist) Add(ip string) {
	wl.mu.Lock()
	defer wl.mu.Unlock()

	if _, ipNet, err := net.ParseCIDR(ip); err == nil {
		wl.allowedNet = append(wl.allowedNet, ipNet)
	} else {
		wl.allowedIPs[ip] = true
	}
}

// Remove removes an IP from the whitelist
func (wl *IPWhitelist) Remove(ip string) {
	wl.mu.Lock()
	defer wl.mu.Unlock()
	delete(wl.allowedIPs, ip)
}
