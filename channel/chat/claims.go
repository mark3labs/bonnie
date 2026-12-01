package chat

import "sync"

// maxClaims bounds a [Claims] set. A long-running server must not grow the
// set without limit.
const maxClaims = 4096

// Claims is the set of platform delivery IDs that a webhook adapter has
// admitted in this process. A platform retries a delivery that it did not see
// acknowledged, so an adapter claims the ID before it dispatches the turn.
//
// The set is in memory only: a restart forgets it, and the runner's own
// bookkeeping bounds the damage of a duplicate. When the set is full it
// starts again from empty. The zero value is ready to use.
type Claims struct {
	mu   sync.Mutex
	seen map[string]bool
}

// Claim records id and reports whether this call is the first for it. An
// empty id is always claimed: a delivery without an ID cannot be a known
// duplicate.
func (c *Claims) Claim(id string) bool {
	if id == "" {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen[id] {
		return false
	}
	if c.seen == nil || len(c.seen) >= maxClaims {
		c.seen = make(map[string]bool)
	}
	c.seen[id] = true
	return true
}
