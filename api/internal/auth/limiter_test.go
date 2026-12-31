package auth

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	t.Parallel()
	now := time.Unix(0, 0)
	l := newLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	for i, want := range []bool{true, true, false} {
		if got := l.take("a"); got != want {
			t.Fatalf("attempt %d: got %v, want %v", i+1, got, want)
		}
	}
	if !l.take("b") {
		t.Fatal("keys are counted separately")
	}
	l.forget("a")
	if !l.take("a") {
		t.Fatal("a forgotten key starts again")
	}
	now = now.Add(time.Minute)
	l.take("c")
	if len(l.entries) != 1 {
		t.Fatalf("finished windows must be dropped, have %d", len(l.entries))
	}
}
