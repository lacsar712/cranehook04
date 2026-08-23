package hook

import "sync"

type TripBreaker struct {
	mu       sync.Mutex
	failures int
	open     bool
	limit    int
}

func NewTripBreaker(limit int) *TripBreaker {
	if limit <= 0 {
		limit = 2
	}
	return &TripBreaker{limit: limit}
}

func (b *TripBreaker) Fail() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.limit {
		b.open = true
	}
}

func (b *TripBreaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	// A successful outbound closes the latch and clears the failure streak.
	// The breaker is a long-lived in-process object shared across requests,
	// so leaving the streak pinned here lets one earlier failure survive a
	// later success; the next minor wobble then re-trips `open` and rejects
	// healthy latch/drop traffic. Reset on every success path.
	b.failures = 0
	b.open = false
}

func (b *TripBreaker) Open() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

func RecordOutcome(b *TripBreaker, err error) {
	if err != nil {
		b.Fail()
		return
	}
	b.Success()
}
