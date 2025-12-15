package url

import (
	"net/url"
	"strings"
)

// Parse parses a raw URL string into a URL structure
//
// Example:
//
//	u, err := url.Parse("https://example.com/path?key=value")
func Parse(rawURL string) (*url.URL, error) {
	return url.Parse(rawURL)
}

// Build constructs a URL from components
//
// Example:
//
//	result := url.Build("https", "example.com", "/api/users", map[string]string{"page": "1"})
func Build(scheme, host, path string, query map[string]string) string {
	u := &url.URL{
		Scheme: scheme,
		Host:   host,
		Path:   path,
	}

	if len(query) > 0 {
		q := u.Query()
		for key, value := range query {
			q.Set(key, value)
		}
		u.RawQuery = q.Encode()
	}

	return u.String()
}

// AddQueryParam adds a query parameter to a URL
//
// Example:
//
//	result := url.AddQueryParam("https://example.com", "key", "value")
func AddQueryParam(rawURL, key, value string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// AddQueryParams adds multiple query parameters to a URL
func AddQueryParams(rawURL string, params map[string]string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	for key, value := range params {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// GetQueryParam gets a query parameter value from a URL
func GetQueryParam(rawURL, key string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	return u.Query().Get(key), nil
}

// GetAllQueryParams gets all query parameters from a URL
func GetAllQueryParams(rawURL string) (map[string][]string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	return u.Query(), nil
}

// RemoveQueryParam removes a query parameter from a URL
func RemoveQueryParam(rawURL, key string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	q.Del(key)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// GetDomain extracts the domain from a URL
//
// Example:
//
//	domain := url.GetDomain("https://api.example.com/path") // "api.example.com"
func GetDomain(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	return u.Host, nil
}

// GetPath extracts the path from a URL
func GetPath(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	return u.Path, nil
}

// GetScheme extracts the scheme (protocol) from a URL
func GetScheme(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	return u.Scheme, nil
}

// IsAbsolute checks if a URL is absolute
func IsAbsolute(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	return u.IsAbs()
}

// IsHTTPS checks if a URL uses HTTPS
func IsHTTPS(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	return strings.ToLower(u.Scheme) == "https"
}

// Join joins URL path segments
//
// Example:
//
//	result := url.Join("https://example.com", "api", "users", "123")
//	// "https://example.com/api/users/123"
func Join(base string, paths ...string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	for _, p := range paths {
		u.Path = strings.TrimSuffix(u.Path, "/") + "/" + strings.TrimPrefix(p, "/")
	}

	return u.String(), nil
}

// Encode encodes a string to be URL-safe
func Encode(s string) string {
	return url.QueryEscape(s)
}

// Decode decodes a URL-encoded string
func Decode(s string) (string, error) {
	return url.QueryUnescape(s)
}

// IsValid checks if a URL is valid
func IsValid(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != ""
}

// Normalize normalizes a URL (lowercase scheme and host)
func Normalize(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)

	return u.String(), nil
}

// StripQueryParams removes all query parameters from a URL
func StripQueryParams(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	u.RawQuery = ""
	return u.String(), nil
}

// GetFragment gets the fragment (hash) from a URL
func GetFragment(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	return u.Fragment, nil
}

// SetFragment sets the fragment (hash) of a URL
func SetFragment(rawURL, fragment string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	u.Fragment = fragment
	return u.String(), nil
}
