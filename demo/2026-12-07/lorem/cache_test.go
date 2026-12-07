package lorem

import "testing"

func TestCacheGetNilEntry(t *testing.T) {
	c := NewCache(false)
	if v, ok := c.Get("dolor"); ok || v != "" {
		t.Fatalf("a key that was never stored: got %q, %v", v, ok)
	}
}
