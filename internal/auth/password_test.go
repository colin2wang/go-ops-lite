package auth

import (
	"strings"
	"testing"
)

func TestGenerateRandomPasswordLength(t *testing.T) {
	for i := 0; i < 10; i++ {
		pwd, err := GenerateRandomPassword()
		if err != nil {
			t.Fatalf("iteration %d: GenerateRandomPassword failed: %v", i, err)
		}
		if len(pwd) != 16 {
			t.Errorf("iteration %d: expected length 16, got %d", i, len(pwd))
		}
	}
}

func TestGenerateRandomPasswordUniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		pwd, _ := GenerateRandomPassword()
		if seen[pwd] {
			t.Errorf("duplicate password generated: %s", pwd)
		}
		seen[pwd] = true
	}
}

func TestGenerateRandomPasswordCharset(t *testing.T) {
	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	for i := 0; i < 50; i++ {
		pwd, _ := GenerateRandomPassword()
		for _, c := range pwd {
			if !strings.ContainsRune(validChars, c) {
				t.Errorf("invalid char '%c' in password", c)
			}
		}
	}
}
