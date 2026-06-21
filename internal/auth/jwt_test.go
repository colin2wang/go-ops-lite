package auth

import (
	"testing"
	"time"
)

func TestJWTTokenExpiration(t *testing.T) {
	manager := NewJWTManager("test-secret", 0)

	token, err := manager.GenerateToken(true)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	time.Sleep(1100 * time.Millisecond)

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Error("expected expired token to fail validation")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	manager1 := NewJWTManager("secret-1", 7)
	manager2 := NewJWTManager("secret-2", 7)

	token, _ := manager1.GenerateToken(true)

	_, err := manager2.ValidateToken(token)
	if err == nil {
		t.Error("expected token signed with wrong secret to fail validation")
	}
}

func TestJWTNonAdminToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	token, err := manager.GenerateToken(false)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if claims.IsAdmin {
		t.Error("expected IsAdmin to be false")
	}
}

func TestJWTEmptyToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	_, err := manager.ValidateToken("")
	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestJWTTamperedToken(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	token, _ := manager.GenerateToken(true)

	tampered := token[:len(token)-5] + "XXXXX"

	_, err := manager.ValidateToken(tampered)
	if err == nil {
		t.Error("expected error for tampered token")
	}
}

func TestJWTClaimsContent(t *testing.T) {
	manager := NewJWTManager("test-secret", 7)

	token, _ := manager.GenerateToken(true)
	claims, _ := manager.ValidateToken(token)

	if claims.ExpiresAt == nil {
		t.Error("expected ExpiresAt to be set")
	}
	if claims.IssuedAt == nil {
		t.Error("expected IssuedAt to be set")
	}

	expiry := claims.ExpiresAt.Time
	if expiry.Before(time.Now()) {
		t.Error("expected expiry to be in the future")
	}
}
