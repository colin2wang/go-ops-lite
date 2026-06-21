package auth

import (
	"testing"
	"time"
)

func TestRateLimiterMultipleIPs(t *testing.T) {
	limiter := NewRateLimiter(3, 1)

	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")

	if !limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP 1 to be locked")
	}

	if limiter.IsLocked("192.168.1.2") {
		t.Error("expected IP 2 to not be locked")
	}
}

func TestRateLimiterResetOneIP(t *testing.T) {
	limiter := NewRateLimiter(2, 1)

	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.2")
	limiter.RecordFailure("192.168.1.2")

	limiter.Reset("192.168.1.1")

	if limiter.IsLocked("192.168.1.1") {
		t.Error("expected IP 1 to be unlocked after reset")
	}
	if !limiter.IsLocked("192.168.1.2") {
		t.Error("expected IP 2 to still be locked")
	}
}

func TestRateLimiterWindowReset(t *testing.T) {
	limiter := NewRateLimiter(3, 1)

	limiter.RecordFailure("192.168.1.1")
	limiter.RecordFailure("192.168.1.1")

	limiter.attempts["192.168.1.1"].FirstAt = time.Now().Add(-6 * time.Minute)

	limiter.RecordFailure("192.168.1.1")

	limiter.mu.Lock()
	count := limiter.attempts["192.168.1.1"].Count
	limiter.mu.Unlock()

	if count != 1 {
		t.Errorf("expected counter to reset to 1 after window, got %d", count)
	}
}

func TestRateLimiterConcurrentAccess(t *testing.T) {
	limiter := NewRateLimiter(100, 1)

	done := make(chan bool)
	for i := 0; i < 50; i++ {
		go func() {
			limiter.RecordFailure("192.168.1.1")
			limiter.IsLocked("192.168.1.1")
			done <- true
		}()
	}
	for i := 0; i < 50; i++ {
		<-done
	}
}

func TestRateLimiterNonExistentIP(t *testing.T) {
	limiter := NewRateLimiter(3, 1)

	if limiter.IsLocked("10.0.0.1") {
		t.Error("expected non-existent IP to not be locked")
	}
}

func TestRateLimiterResetNonExistent(t *testing.T) {
	limiter := NewRateLimiter(3, 1)

	limiter.Reset("10.0.0.1")

	if limiter.IsLocked("10.0.0.1") {
		t.Error("expected non-existent IP to not be locked after reset")
	}
}
