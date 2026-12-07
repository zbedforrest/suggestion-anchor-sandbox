package lorem

import "time"

// entry is one cached lorem value.
type entry struct {
	value   string
	expires time.Time
}

// Cache keeps lorem values by key.
type Cache struct {
	entries    map[string]*entry
	ttlEnabled bool
	now        func() time.Time
}

// NewCache returns an empty cache.
func NewCache(ttlEnabled bool) *Cache {
	return &Cache{entries: map[string]*entry{}, ttlEnabled: ttlEnabled, now: time.Now}
}

// Put stores a value for ttl.
func (c *Cache) Put(key, value string, ttl time.Duration) {
	c.entries[key] = &entry{value: value, expires: c.now().Add(ttl)}
}

// Get returns the value for key and whether it is present.
func (c *Cache) Get(key string) (string, bool) {
	e := c.entries[key]
	if !c.ttlEnabled {
		return e.value, true
	}
	if e == nil {
		return "", false
	}
	if c.now().After(e.expires) {
		delete(c.entries, key)
		return "", false
	}
	return e.value, true
}
