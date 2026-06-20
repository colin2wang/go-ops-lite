package auth

import (
	"sync"
	"time"
)

type LoginAttempt struct {
	Count       int
	FirstAt     time.Time
	LockedUntil time.Time
}

type RateLimiter struct {
	mu             sync.Mutex
	attempts       map[string]*LoginAttempt
	maxAttempts    int
	lockoutMinutes int
}

func NewRateLimiter(maxAttempts, lockoutMinutes int) *RateLimiter {
	return &RateLimiter{
		attempts:       make(map[string]*LoginAttempt),
		maxAttempts:    maxAttempts,
		lockoutMinutes: lockoutMinutes,
	}
}

func (r *RateLimiter) IsLocked(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	attempt, exists := r.attempts[ip]
	if !exists {
		return false
	}
	if !attempt.LockedUntil.IsZero() && time.Now().Before(attempt.LockedUntil) {
		return true
	}
	if !attempt.LockedUntil.IsZero() && time.Now().After(attempt.LockedUntil) {
		delete(r.attempts, ip)
		return false
	}
	return false
}

func (r *RateLimiter) RecordFailure(ip string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	attempt, exists := r.attempts[ip]
	if !exists {
		attempt = &LoginAttempt{FirstAt: time.Now()}
		r.attempts[ip] = attempt
	}

	if time.Since(attempt.FirstAt) > 5*time.Minute {
		attempt.Count = 0
		attempt.FirstAt = time.Now()
	}

	attempt.Count++
	if attempt.Count >= r.maxAttempts {
		attempt.LockedUntil = time.Now().Add(time.Duration(r.lockoutMinutes) * time.Minute)
	}
}

func (r *RateLimiter) Reset(ip string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.attempts, ip)
}
