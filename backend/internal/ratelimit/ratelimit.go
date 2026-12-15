// Package ratelimit реализует in-memory ограничение частоты запросов.
// Для одного инстанса MVP этого достаточно; при горизонтальном
// масштабировании лимиты нужно вынести в Redis.
package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	idleTTL      = 30 * time.Minute
	cleanupEvery = 5 * time.Minute
	maxEntries   = 10000
)

type entry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// Limiter хранит token bucket на каждый ключ (пользователь или IP).
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*entry
	limit     rate.Limit
	burst     int
	lastSweep time.Time
	now       func() time.Time
}

// New создаёт лимитер. limit — событий в секунду, burst — запас.
func New(limit rate.Limit, burst int) *Limiter {
	if burst <= 0 {
		burst = 1
	}
	return &Limiter{
		buckets: make(map[string]*entry),
		limit:   limit,
		burst:   burst,
		now:     time.Now,
	}
}

// Allow сообщает, можно ли выполнить запрос для ключа.
func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepLocked(now)

	e := l.buckets[key]
	if e == nil {
		e = &entry{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.buckets[key] = e
	}
	e.lastSeen = now
	return e.limiter.Allow()
}

// sweepLocked удаляет редко используемые ключи, чтобы карта не росла.
func (l *Limiter) sweepLocked(now time.Time) {
	if len(l.buckets) < maxEntries && now.Sub(l.lastSweep) < cleanupEvery {
		return
	}
	l.lastSweep = now
	for key, e := range l.buckets {
		if now.Sub(e.lastSeen) > idleTTL {
			delete(l.buckets, key)
		}
	}
}
