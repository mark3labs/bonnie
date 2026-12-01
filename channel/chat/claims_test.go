package chat

import (
	"strconv"
	"sync"
	"testing"
)

// A platform retry carries the same ID, and only the first delivery is
// admitted. A delivery without an ID is never refused.
func TestClaimsAdmitsEachIDOnce(t *testing.T) {
	t.Parallel()
	var c Claims
	if !c.Claim("a") || c.Claim("a") {
		t.Fatal("an ID was not claimed exactly once")
	}
	if !c.Claim("b") {
		t.Fatal("a second ID was refused")
	}
	for range 2 {
		if !c.Claim("") {
			t.Fatal("an empty ID was refused")
		}
	}
}

// The set starts again when it is full, so a long-running server holds at
// most maxClaims IDs.
func TestClaimsIsBounded(t *testing.T) {
	t.Parallel()
	var c Claims
	for i := range maxClaims {
		if !c.Claim(strconv.Itoa(i)) {
			t.Fatalf("ID %d was refused", i)
		}
	}
	if c.Claim("0") {
		t.Fatal("a full set forgot an ID before the reset")
	}
	if !c.Claim("next") {
		t.Fatal("the ID that fills the set was refused")
	}
	if len(c.seen) != 1 {
		t.Fatalf("the set holds %d IDs after the reset, want 1", len(c.seen))
	}
}

// Concurrent deliveries of one ID admit exactly one.
func TestClaimsConcurrent(t *testing.T) {
	t.Parallel()
	var c Claims
	var wg sync.WaitGroup
	var mu sync.Mutex
	admitted := 0
	for range 32 {
		wg.Go(func() {
			if c.Claim("same") {
				mu.Lock()
				admitted++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if admitted != 1 {
		t.Fatalf("%d deliveries were admitted, want 1", admitted)
	}
}
