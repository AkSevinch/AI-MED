package ratelimit

import (
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestLimiterAllowsBurstThenDenies(t *testing.T) {
	l := New(rate.Every(time.Hour), 3)
	for i := 0; i < 3; i++ {
		if !l.Allow("user:1") {
			t.Fatalf("request %d denied, want allowed", i+1)
		}
	}
	if l.Allow("user:1") {
		t.Fatal("request above burst allowed")
	}
	if !l.Allow("user:2") {
		t.Fatal("another key must have its own bucket")
	}
}

func TestLimiterNilAllows(t *testing.T) {
	var l *Limiter
	if !l.Allow("x") {
		t.Fatal("nil limiter must allow")
	}
}

func TestLimiterSweepsIdleKeys(t *testing.T) {
	l := New(rate.Every(time.Hour), 1)
	now := time.Now()
	l.now = func() time.Time { return now }
	if !l.Allow("old") {
		t.Fatal("first request denied")
	}
	now = now.Add(idleTTL + time.Minute)
	if !l.Allow("fresh") {
		t.Fatal("fresh request denied")
	}
	if _, ok := l.buckets["old"]; ok {
		t.Fatal("idle key was not swept")
	}
}
