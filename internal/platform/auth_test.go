package platform

import (
	"context"
	"testing"
	"time"
)

// MockTokenStore implements TokenStore for testing
type MockTokenStore struct {
	tokens map[string]struct {
		userID int64
		expiry time.Time
	}
}

func NewMockTokenStore() *MockTokenStore {
	return &MockTokenStore{tokens: make(map[string]struct {
		userID int64
		expiry time.Time
	})}
}

func (m *MockTokenStore) Save(ctx context.Context, tokenHash string, userID int64, expiry time.Time) error {
	m.tokens[tokenHash] = struct {
		userID int64
		expiry time.Time
	}{userID, expiry}
	return nil
}

func (m *MockTokenStore) Get(ctx context.Context, tokenHash string) (int64, time.Time, error) {
	if t, ok := m.tokens[tokenHash]; ok {
		return t.userID, t.expiry, nil
	}
	return 0, time.Time{}, ErrTokenInvalid
}

func (m *MockTokenStore) Delete(ctx context.Context, tokenHash string) error {
	delete(m.tokens, tokenHash)
	return nil
}

func (m *MockTokenStore) DeleteUserTokens(ctx context.Context, userID int64) error {
	for k, v := range m.tokens {
		if v.userID == userID {
			delete(m.tokens, k)
		}
	}
	return nil
}

func TestHashPassword_VerifyPassword(t *testing.T) {
	password := "test-password-123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword returned empty string")
	}

	// Verify correct password
	ok, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}
	if !ok {
		t.Fatal("VerifyPassword should return true for correct password")
	}

	// Verify wrong password
	ok, err = VerifyPassword("wrong-password", hash)
	if err != nil {
		t.Fatalf("VerifyPassword failed: %v", err)
	}
	if ok {
		t.Fatal("VerifyPassword should return false for wrong password")
	}
}

func TestVerifyPassword_InvalidHash(t *testing.T) {
	_, err := VerifyPassword("password", "invalid-hash")
	if err == nil {
		t.Fatal("VerifyPassword should return error for invalid hash format")
	}
}

func TestGenerateToken(t *testing.T) {
	token1, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token1 == "" {
		t.Fatal("GenerateToken returned empty string")
	}

	token2, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token1 == token2 {
		t.Fatal("GenerateToken should generate unique tokens")
	}
}

func TestAuthService_Login_Logout_ValidateToken(t *testing.T) {
	store := NewMockTokenStore()
	svc := NewAuthService(store, []byte("test-secret"), time.Hour)

	ctx := context.Background()

	// Login
	token, err := svc.Login(ctx, 42)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if token == "" {
		t.Fatal("Login returned empty token")
	}

	// Validate token
	userID, err := svc.ValidateToken(ctx, token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if userID != 42 {
		t.Fatalf("ValidateToken returned wrong userID: got %d, want 42", userID)
	}

	// Logout
	err = svc.Logout(ctx, token)
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	// Validate after logout should fail
	_, err = svc.ValidateToken(ctx, token)
	if err != ErrTokenInvalid {
		t.Fatalf("ValidateToken after logout should return ErrTokenInvalid, got %v", err)
	}
}

func TestAuthService_ValidateToken_Expired(t *testing.T) {
	store := NewMockTokenStore()
	svc := NewAuthService(store, []byte("test-secret"), -time.Hour) // negative TTL = expired

	ctx := context.Background()

	token, err := svc.Login(ctx, 42)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	_, err = svc.ValidateToken(ctx, token)
	if err != ErrTokenExpired {
		t.Fatalf("ValidateToken should return ErrTokenExpired, got %v", err)
	}
}

func TestAuthService_ValidateToken_Invalid(t *testing.T) {
	store := NewMockTokenStore()
	svc := NewAuthService(store, []byte("test-secret"), time.Hour)

	ctx := context.Background()

	_, err := svc.ValidateToken(ctx, "invalid-token")
	if err != ErrTokenInvalid {
		t.Fatalf("ValidateToken should return ErrTokenInvalid for unknown token, got %v", err)
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(3, time.Second)

	// First 3 requests allowed
	for i := 0; i < 3; i++ {
		if !limiter.Allow("test-key") {
			t.Fatalf("Request %d should be allowed", i+1)
		}
	}

	// 4th request denied
	if limiter.Allow("test-key") {
		t.Fatal("4th request should be denied")
	}

	// Different key should be allowed
	if !limiter.Allow("other-key") {
		t.Fatal("Different key should have separate limit")
	}
}

func TestSubtleConstantTimeCompare(t *testing.T) {
	if !subtleConstantTimeCompare([]byte("abc"), []byte("abc")) {
		t.Fatal("Equal slices should return true")
	}
	if subtleConstantTimeCompare([]byte("abc"), []byte("abd")) {
		t.Fatal("Different slices should return false")
	}
	if subtleConstantTimeCompare([]byte("abc"), []byte("abcd")) {
		t.Fatal("Different length slices should return false")
	}
}
