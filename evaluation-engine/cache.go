package evalengine

import (
	"container/list"
	"sync"
)

type cache struct {
	mu     sync.Mutex
	limit  int
	byText map[string]*list.Element
	recent *list.List
}

type cacheEntry struct {
	text       string
	expression *expression
}

func newCache(limit int) *cache {
	return &cache{limit: limit, byText: make(map[string]*list.Element), recent: list.New()}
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
	cache.mu.Lock()
	defer cache.mu.Unlock()
	element, ok := cache.byText[text]
	if !ok {
		return nil
	}
	cache.recent.MoveToFront(element)
	return element.Value.(*cacheEntry).expression
}

func (cache *cache) keep(text string, compiled *expression) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if element, ok := cache.byText[text]; ok {
		cache.recent.MoveToFront(element)
		return
	}
	cache.byText[text] = cache.recent.PushFront(&cacheEntry{text: text, expression: compiled})
	if cache.recent.Len() > cache.limit {
		oldest := cache.recent.Remove(cache.recent.Back()).(*cacheEntry)
		delete(cache.byText, oldest.text)
	}
}
