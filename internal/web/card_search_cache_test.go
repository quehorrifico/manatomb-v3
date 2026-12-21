package web

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCardSearchSuggestionsCacheHitAndExpiry(t *testing.T) {
	var cache cardSearchSuggestionCache
	calls := 0
	load := func() ([]string, error) {
		calls++
		return []string{"Creature", "Elf"}, nil
	}
	first, err := cache.get(context.Background(), load)
	if err != nil {
		t.Fatal(err)
	}
	first[0] = "Changed"
	second, err := cache.get(context.Background(), load)
	if err != nil || calls != 1 || !reflect.DeepEqual(second, []string{"Creature", "Elf"}) {
		t.Fatalf("cached suggestions = %v, calls = %d, err = %v", second, calls, err)
	}
	second[0] = "Changed again"
	cache.expiresAt = time.Now().Add(-time.Second)
	third, err := cache.get(context.Background(), load)
	if err != nil || calls != 2 || third[0] != "Creature" {
		t.Fatalf("refreshed suggestions = %v, calls = %d, err = %v", third, calls, err)
	}
}

func TestCardSearchSuggestionsCacheDoesNotCacheFailure(t *testing.T) {
	var cache cardSearchSuggestionCache
	loadErr := errors.New("database unavailable")
	_, err := cache.get(context.Background(), func() ([]string, error) { return nil, loadErr })
	if !errors.Is(err, loadErr) {
		t.Fatal(err)
	}
	values, err := cache.get(context.Background(), func() ([]string, error) { return []string{"LEA"}, nil })
	if err != nil || !reflect.DeepEqual(values, []string{"LEA"}) {
		t.Fatalf("retry = %v, %v", values, err)
	}
}

func TestCardSearchSuggestionsCacheSharesLoadAndAllowsCancellation(t *testing.T) {
	var cache cardSearchSuggestionCache
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	load := func() ([]string, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return []string{"Elf"}, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			values, err := cache.get(context.Background(), load)
			if err != nil || !reflect.DeepEqual(values, []string{"Elf"}) {
				t.Errorf("suggestions = %v, err = %v", values, err)
			}
		}()
	}
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := cache.get(ctx, load); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled request err = %v", err)
	}
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("concurrent loads = %d, want 1", calls.Load())
	}
}
