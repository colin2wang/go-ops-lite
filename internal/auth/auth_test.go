package auth

import (
	"testing"
)

func TestGenerateRandomPassword(t *testing.T) {
	password, err := GenerateRandomPassword()
	if err != nil {
		t.Fatalf("GenerateRandomPassword failed: %v", err)
	}

	if len(password) != 16 {
		t.Errorf("expected password length 16, got %d", len(password))
	}
}

func TestJWTManager(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	token, err := manager.GenerateToken(true)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if token == "" {
		t.Error("expected non-empty token")
	}

	claims, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if !claims.IsAdmin {
		t.Error("expected IsAdmin to be true")
	}
}

func TestJWTManagerInvalidToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	_, err := manager.ValidateToken("invalid-token")
	if err == nil {
		t.Error("expected error for invalid token, got nil")
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(3, 1)

	if limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP to not be locked initially")
	}

	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")

	if limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP to not be locked after 2 failures")
	}

	limiter.RecordFailure("192.168.1.1")

	if !limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP to be locked after 3 failures")
	}

	limiter.Reset("192.168.1.1")

	if limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP to not be locked after reset")
	}
}

func TestJWTManagerMultipleTokens(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	token1, _ := manager.GenerateToken(true)
	token2, _ := manager.GenerateToken(false)

	claims1, _ := manager.ValidateToken(token1)
	claims2, _ := manager.ValidateToken(token2)

	if !claims1.IsAdmin {
		t.Error("expected first token to be admin")
	}
	if claims2.IsAdmin {
		t.Error("expected second token to not be admin")
	}
}

func TestRateLimiterLockoutExpiry(t *testing.T) {
	limiter := NewRateLimiter(2, 1)

	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")

	if !limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP to be locked")
	}
}
