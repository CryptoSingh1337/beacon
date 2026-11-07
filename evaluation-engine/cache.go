package evaluation_engine

import (
	"container/list"
	"sync"

	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"
)

type compiledCache struct {
	mu     sync.Mutex
	limit  int
	byId   map[string]*list.Element
	recent *list.List
}

func newCompiledCache(limit int) *compiledCache {
	return &compiledCache{limit: limit, byId: make(map[string]*list.Element), recent: list.New()}
}

func (cache *compiledCache) compile(id string, version uint64, compile func() (*rules.CompiledRule, error)) (*rules.CompiledRule, error) {
	if id == "" {
		return compile()
	}
	if cached := cache.find(id, version); cached != nil {
		return cached, nil
	}
	compiled, err := compile()
	if err != nil {
		return nil, err
	}
	cache.keep(compiled)
	return compiled, nil
}

func (cache *compiledCache) find(id string, version uint64) *rules.CompiledRule {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	element, ok := cache.byId[id]
	if !ok {
		return nil
	}
	compiled := element.Value.(*rules.CompiledRule)
	if compiled.Version() != version {
		return nil
	}
	cache.recent.MoveToFront(element)
	return compiled
}

func (cache *compiledCache) keep(compiled *rules.CompiledRule) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if element, ok := cache.byId[compiled.Id()]; ok {
		element.Value = compiled
		cache.recent.MoveToFront(element)
	} else {
		cache.byId[compiled.Id()] = cache.recent.PushFront(compiled)
	}
	if cache.recent.Len() > cache.limit {
		oldest := cache.recent.Remove(cache.recent.Back()).(*rules.CompiledRule)
		delete(cache.byId, oldest.Id())
	}
}
