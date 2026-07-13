package middleware

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(1, 1)
	now := time.Now()
	if !rl.Allow("127.0.0.1", now) {
		t.Fatal("first request should be allowed")
	}
	if rl.Allow("127.0.0.1", now) {
		t.Fatal("second request should be denied")
	}
}
