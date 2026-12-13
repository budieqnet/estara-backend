package platform

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// Auth errors
var (
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrTokenExpired       = errors.New("auth: token expired")
	ErrTokenInvalid       = errors.New("auth: token invalid")
	ErrUserNotFound       = errors.New("auth: user not found")
)

// Argon2id parameters
const (
	argonTime    = 1
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
	tokenLen     = 32
)

// HashPassword hashes a password using Argon2id.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Format: $argon2id$v=19$m=65536,t=1,p=4$salt$hash
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// VerifyPassword verifies a password against an Argon2id hash.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, errors.New("auth: invalid hash format")
	}

	var memory, iterations, parallelism uint32
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism)
	if err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	computedHash := argon2.IDKey([]byte(password), salt, iterations, memory, uint8(parallelism), uint32(len(hash)))
	return subtleConstantTimeCompare(hash, computedHash), nil
}

// subtleConstantTimeCompare compares two byte slices in constant time.
func subtleConstantTimeCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}

// GenerateToken generates a secure random token.
func GenerateToken() (string, error) {
	b := make([]byte, tokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// TokenStore defines the interface for token storage.
type TokenStore interface {
	Save(ctx context.Context, tokenHash string, userID int64, expiry time.Time) error
	Get(ctx context.Context, tokenHash string) (userID int64, expiry time.Time, err error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteUserTokens(ctx context.Context, userID int64) error
}

// AuthService handles authentication logic.
type AuthService struct {
	store      TokenStore
	secretKey  []byte
	tokenTTL   time.Duration
	hashToken  func(string) string
}

// NewAuthService creates a new AuthService.
func NewAuthService(store TokenStore, secretKey []byte, tokenTTL time.Duration) *AuthService {
	return &AuthService{
		store:     store,
		secretKey: secretKey,
		tokenTTL:  tokenTTL,
		hashToken: func(t string) string {
			// Simple hash for token storage (in production, use proper keyed hash)
			return fmt.Sprintf("%x", argon2.IDKey([]byte(t), secretKey, 1, 64*1024, 4, 32))
		},
	}
}

// Login authenticates a user and returns a token.
func (s *AuthService) Login(ctx context.Context, userID int64) (string, error) {
	token, err := GenerateToken()
	if err != nil {
		return "", err
	}

	tokenHash := s.hashToken(token)
	expiry := time.Now().Add(s.tokenTTL)

	if err := s.store.Save(ctx, tokenHash, userID, expiry); err != nil {
		return "", err
	}

	return token, nil
}

// Logout invalidates a token.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	tokenHash := s.hashToken(token)
	return s.store.Delete(ctx, tokenHash)
}

// ValidateToken validates a token and returns the user ID.
func (s *AuthService) ValidateToken(ctx context.Context, token string) (int64, error) {
	tokenHash := s.hashToken(token)
	userID, expiry, err := s.store.Get(ctx, tokenHash)
	if err != nil {
		return 0, ErrTokenInvalid
	}
	if time.Now().After(expiry) {
		_ = s.store.Delete(ctx, tokenHash)
		return 0, ErrTokenExpired
	}
	return userID, nil
}

// AuthMiddleware creates middleware that validates tokens from Authorization header.
func (s *AuthService) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
			return
		}

		userID, err := s.ValidateToken(r.Context(), parts[1])
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Add user ID to context
		ctx := context.WithValue(r.Context(), userIDKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// userIDKey is a context key for user ID.
type userIDKey struct{}

// GetUserID extracts user ID from context.
func GetUserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok
}

// CSRFMiddleware adds CSRF protection for state-changing requests.
func CSRFMiddleware(secretKey []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" {
				next.ServeHTTP(w, r)
				return
			}

			csrfToken := r.Header.Get("X-CSRF-Token")
			if csrfToken == "" {
				http.Error(w, "missing CSRF token", http.StatusForbidden)
				return
			}

			// In production, validate CSRF token against session
			// For now, just check presence
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimiter provides simple in-memory rate limiting.
type RateLimiter struct {
	requests map[string][]time.Time
	limit    int
	window   time.Duration
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

// Allow checks if a request is allowed under rate limit.
func (rl *RateLimiter) Allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-rl.window)

	requests := rl.requests[key]
	var valid []time.Time
	for _, t := range requests {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= rl.limit {
		rl.requests[key] = valid
		return false
	}

	valid = append(valid, now)
	rl.requests[key] = valid
	return true
}

// RateLimitMiddleware creates rate limiting middleware.
func RateLimitMiddleware(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.RemoteAddr
			if !limiter.Allow(key) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
