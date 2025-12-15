package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

// Claims represents JWT claims
type Claims struct {
	UserID string                 `json:"user_id"`
	Email  string                 `json:"email,omitempty"`
	Role   string                 `json:"role,omitempty"`
	Extra  map[string]interface{} `json:"extra,omitempty"`
	jwt.RegisteredClaims
}

// Config holds JWT configuration
type Config struct {
	Secret          string
	Issuer          string
	AccessDuration  time.Duration
	RefreshDuration time.Duration
}

// Manager handles JWT token operations
type Manager struct {
	config Config
}

// New creates a new JWT manager
//
// Example:
//
//	jwtManager := jwt.New(jwt.Config{
//	    Secret:         "your-secret-key",
//	    Issuer:         "your-app",
//	    AccessDuration: 15 * time.Minute,
//	})
func New(cfg Config) *Manager {
	if cfg.AccessDuration == 0 {
		cfg.AccessDuration = 15 * time.Minute
	}
	if cfg.RefreshDuration == 0 {
		cfg.RefreshDuration = 7 * 24 * time.Hour
	}

	return &Manager{config: cfg}
}

// GenerateAccessToken generates an access token
//
// Example:
//
//	token, err := jwtManager.GenerateAccessToken("user123", "user@example.com", "admin")
func (m *Manager) GenerateAccessToken(userID, email, role string) (string, error) {
	return m.generateToken(userID, email, role, m.config.AccessDuration)
}

// GenerateRefreshToken generates a refresh token
func (m *Manager) GenerateRefreshToken(userID, email, role string) (string, error) {
	return m.generateToken(userID, email, role, m.config.RefreshDuration)
}

// generateToken generates a JWT token
func (m *Manager) generateToken(userID, email, role string, duration time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.config.Issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.config.Secret))
}

// ValidateToken validates a JWT token and returns the claims
//
// Example:
//
//	claims, err := jwtManager.ValidateToken(tokenString)
func (m *Manager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.config.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// RefreshToken refreshes an access token using a refresh token
func (m *Manager) RefreshToken(refreshToken string) (string, error) {
	claims, err := m.ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	return m.GenerateAccessToken(claims.UserID, claims.Email, claims.Role)
}

// GenerateTokenPair generates both access and refresh tokens
func (m *Manager) GenerateTokenPair(userID, email, role string) (accessToken, refreshToken string, err error) {
	accessToken, err = m.GenerateAccessToken(userID, email, role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = m.GenerateRefreshToken(userID, email, role)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ExtractToken extracts the token from the Authorization header
func ExtractToken(authHeader string) string {
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	return authHeader
}
