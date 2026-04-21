package ratelimit

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

type WindowLimit struct {
	Window time.Duration
	Limit  int
}

type RateLimiter struct {
	mu     sync.Mutex
	limits []WindowLimit
	history []time.Time
	persistence Persistence
	key         string
}

type Persistence interface {
	Save(ctx context.Context, key string, history []time.Time) error
	Load(ctx context.Context, key string) ([]time.Time, error)
}

func NewRateLimiter(key string, limits []WindowLimit, p Persistence) *RateLimiter {
	rl := &RateLimiter{
		key:         key,
		limits:      limits,
		persistence: p,
		history:     make([]time.Time, 0),
	}

	// Load initial state if persistence is available
	if p != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h, err := p.Load(ctx, key)
		if err == nil {
			rl.history = h
		}
	}

	return rl
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for {
		now := time.Now()
		rl.cleanup(now)

		waitDuration := rl.getWaitDuration(now)
		if waitDuration <= 0 {
			rl.history = append(rl.history, now)
			if rl.persistence != nil {
				_ = rl.persistence.Save(ctx, rl.key, rl.history)
			}
			return nil
		}

		rl.mu.Unlock()
		select {
		case <-ctx.Done():
			rl.mu.Lock()
			return ctx.Err()
		case <-time.After(waitDuration):
			rl.mu.Lock()
		}
	}
}

func (rl *RateLimiter) cleanup(now time.Time) {
	maxWindow := time.Duration(0)
	for _, l := range rl.limits {
		if l.Window > maxWindow {
			maxWindow = l.Window
		}
	}

	cutoff := now.Add(-maxWindow)
	i := 0
	for i < len(rl.history) && rl.history[i].Before(cutoff) {
		i++
	}
	rl.history = rl.history[i:]
}

func (rl *RateLimiter) getWaitDuration(now time.Time) time.Duration {
	var maxWait time.Duration

	for _, l := range rl.limits {
		cutoff := now.Add(-l.Window)
		count := 0
		var oldestInWindow time.Time
		found := false

		for _, t := range rl.history {
			if t.After(cutoff) {
				if !found {
					oldestInWindow = t
					found = true
				}
				count++
			}
		}

		if count >= l.Limit {
			// Must wait until oldest entry in window falls out
			wait := oldestInWindow.Add(l.Window).Sub(now)
			if wait > maxWait {
				maxWait = wait
			}
		}
	}

	return maxWait
}

type SQLitePersistence struct {
	repo interface {
		SaveRateLimitState(ctx context.Context, key string, value string) error
		GetRateLimitState(ctx context.Context, key string) (string, error)
	}
}

func NewSQLitePersistence(repo interface {
	SaveRateLimitState(ctx context.Context, key string, value string) error
	GetRateLimitState(ctx context.Context, key string) (string, error)
}) *SQLitePersistence {
	return &SQLitePersistence{repo: repo}
}

func (p *SQLitePersistence) Save(ctx context.Context, key string, history []time.Time) error {
	data, err := json.Marshal(history)
	if err != nil {
		return err
	}
	return p.repo.SaveRateLimitState(ctx, key, string(data))
}

func (p *SQLitePersistence) Load(ctx context.Context, key string) ([]time.Time, error) {
	val, err := p.repo.GetRateLimitState(ctx, key)
	if err != nil {
		return nil, err
	}
	if val == "" {
		return []time.Time{}, nil
	}
	var history []time.Time
	err = json.Unmarshal([]byte(val), &history)
	return history, err
}
