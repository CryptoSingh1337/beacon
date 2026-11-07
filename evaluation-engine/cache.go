package evalengine

import (
	"sync"
	"sync/atomic"
)

type cache struct {
	limit   int
	byText  sync.Map
	mu      sync.Mutex
	entries []*cacheEntry
	hand    int
}

type cacheEntry struct {
	text       string
	expression *expression
	used       atomic.Bool
}

func newCache(limit int) *cache {
	return &cache{limit: limit}
}

func (cache *cache) compile(text string) (*expression, error) {
	if compiled := cache.find(text); compiled != nil {
		return compiled, nil
	}
	compiled, err := compile(text)
	if err != nil {
		return nil, err
	}
	cache.keep(text, compiled)
	return compiled, nil
}

func (cache *cache) find(text string) *expression {
	value, ok := cache.byText.Load(text)
	if !ok {
		return nil
	}
	entry := value.(*cacheEntry)
	if !entry.used.Load() {
		entry.used.Store(true)
	}
	return entry.expression
}

func (cache *cache) keep(text string, compiled *expression) {
	if cache.limit <= 0 {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if _, ok := cache.byText.Load(text); ok {
		return
	}
	entry := &cacheEntry{text: text, expression: compiled}
	if len(cache.entries) < cache.limit {
		cache.entries = append(cache.entries, entry)
	} else {
		cache.entries[cache.evict()] = entry
	}
	cache.byText.Store(text, entry)
}

func (cache *cache) evict() int {
	for {
		slot, entry := cache.hand, cache.entries[cache.hand]
		cache.hand = (cache.hand + 1) % len(cache.entries)
		if entry.used.Load() {
			entry.used.Store(false)
			continue
		}
		cache.byText.Delete(entry.text)
		return slot
	}
}
