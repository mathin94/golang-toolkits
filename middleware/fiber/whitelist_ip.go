package fiber

import (
	"net"
	"sync"

	"github.com/gofiber/fiber/v2"
)

// IPWhitelist is IP whitelist middleware for Fiber framework
type IPWhitelist struct {
	allowedIPs map[string]bool
	allowedNet []*net.IPNet
	mu         sync.RWMutex
}

// NewIPWhitelist creates a new IP whitelist middleware
//
// Example:
//
//	whitelist := fiber.NewIPWhitelist([]string{"127.0.0.1", "192.168.1.0/24"})
//	app.Use(whitelist.Handler())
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

// Handler returns Fiber middleware handler
func (wl *IPWhitelist) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()

		if !wl.isAllowed(ip) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access denied",
			})
		}

		return c.Next()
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
