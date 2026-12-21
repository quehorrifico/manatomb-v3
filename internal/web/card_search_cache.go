package web

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Types and sets only change when the card catalog is updated. Avoid scanning
// the whole catalog for every search page; a short TTL also lets new imports
// become visible without restarting the app.
const cardSearchSuggestionsTTL = 15 * time.Minute

type cardSearchSuggestionCache struct {
	mu        sync.Mutex
	values    []string
	expiresAt time.Time
	loading   chan struct{}
}

// Results are immutable to the cache's callers. Concurrent cache misses share
// one load, but a waiting request can still be canceled. Errors aren't cached.
func (c *cardSearchSuggestionCache) get(ctx context.Context, load func() ([]string, error)) ([]string, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c.mu.Lock()
		if time.Now().Before(c.expiresAt) {
			values := append([]string(nil), c.values...)
			c.mu.Unlock()
			return values, nil
		}
		if loading := c.loading; loading != nil {
			c.mu.Unlock()
			select {
			case <-loading:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		c.loading = make(chan struct{})
		c.mu.Unlock()

		values, err := load()
		c.mu.Lock()
		if err == nil {
			c.values = append([]string(nil), values...)
			c.expiresAt = time.Now().Add(cardSearchSuggestionsTTL)
		}
		close(c.loading)
		c.loading = nil
		c.mu.Unlock()
		return values, err
	}
}

func (a *App) cardSearchSuggestions(r *http.Request) ([]string, []string) {
	types, err := a.cardSearchTypes.get(r.Context(), func() ([]string, error) {
		return loadCardSearchTypeSuggestions(r, a.DB)
	})
	if err != nil || len(types) == 0 {
		types = fallbackCardTypeSuggestions()
	}
	sets, _ := a.cardSearchSets.get(r.Context(), func() ([]string, error) {
		return loadCardSearchSetSuggestions(r, a.DB)
	})
	return types, sets
}
