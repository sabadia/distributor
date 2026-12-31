package auth

import (
	"sync"
	"time"
)

// limiter counts attempts per key in fixed windows. It lives in one process:
// several servers would each allow the limit.
type limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	entries map[string]*window
	swept   time.Time
}

type window struct {
	count int
	ends  time.Time
}

func newLimiter(maxAttempts int, length time.Duration) *limiter {
	return &limiter{max: maxAttempts, window: length, now: time.Now, entries: map[string]*window{}}
}

// take counts one attempt and reports whether it is within the limit.
func (l *limiter) take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// Finished windows are dropped once per window, so memory follows recent traffic.
	if now.Sub(l.swept) >= l.window {
		for k, w := range l.entries {
			if !now.Before(w.ends) {
				delete(l.entries, k)
			}
		}
		l.swept = now
	}
	w := l.entries[key]
	if w == nil || !now.Before(w.ends) {
		w = &window{ends: now.Add(l.window)}
		l.entries[key] = w
	}
	if w.count >= l.max {
		return false
	}
	w.count++
	return true
}

// forget clears a key after a success.
func (l *limiter) forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}
