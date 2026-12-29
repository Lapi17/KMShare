package main

import (
	"sync"
	"time"
)

// limiter counts failed password attempts in a sliding window.
type limiter struct {
	mu     sync.Mutex
	window time.Duration
	fails  map[string][]time.Time
	now    func() time.Time
}

func newLimiter(window time.Duration) *limiter {
	return &limiter{window: window, fails: map[string][]time.Time{}, now: time.Now}
}

func (l *limiter) recent(key string) []time.Time {
	list, cut := l.fails[key], l.now().Add(-l.window)
	for len(list) > 0 && !list[0].After(cut) {
		list = list[1:]
	}
	if len(list) == 0 {
		delete(l.fails, key)
	} else {
		l.fails[key] = list
	}
	return list
}

func (l *limiter) blocked(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key)) >= max
}

func (l *limiter) fail(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.fails) > 10000 { // forget what has expired
		for k := range l.fails {
			l.recent(k)
		}
		if len(l.fails) > 100000 { // an attack from very many addresses must not use up the memory
			return
		}
	}
	for _, k := range keys {
		if list := l.recent(k); len(list) < 200 {
			l.fails[k] = append(list, l.now())
		}
	}
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}
