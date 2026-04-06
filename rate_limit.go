package main

import (
	"sync"
	"time"
)

type rateLimitEntry struct {
	Count int
	Date  string // Format "2006-01-02"
}

type IPLoginRateLimiter struct {
	mu      sync.Mutex
	records map[string]*rateLimitEntry
}

var loginRateLimiter = &IPLoginRateLimiter{
	records: make(map[string]*rateLimitEntry),
}

func (rl *IPLoginRateLimiter) RecordFailure(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	entry, exists := rl.records[ip]

	if !exists {
		rl.records[ip] = &rateLimitEntry{
			Count: 1,
			Date:  today,
		}
		return
	}

	if entry.Date != today {
		entry.Date = today
		entry.Count = 1
	} else {
		entry.Count++
	}
}

func (rl *IPLoginRateLimiter) CanLogin(ip string, maxTries int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	entry, exists := rl.records[ip]

	if !exists {
		return true
	}

	if entry.Date != today {
		return true
	}

	return entry.Count < maxTries
}

func (rl *IPLoginRateLimiter) Reset(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.records, ip)
}
