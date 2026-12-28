package selector

import (
	"sync"
	"testing"

	"github.com/ManoloEsS/load_balancer/internal/backend"
	"github.com/stretchr/testify/assert"
)

func TestRoundRobin(t *testing.T) {
	servers := []backend.Server{{Address: "c"}, {Address: "a"}, {Address: "b"}}
	s := NewSelector("round_robin", servers)

	for i, want := range []string{"c", "a", "b", "c", "a", "b", "c"} {
		assert.Equal(t, want, s.Select().Address, "selection %d", i)
	}
}

func TestRoundRobinConcurrent(t *testing.T) {
	s := NewSelector("round_robin", []backend.Server{{Address: "a"}, {Address: "b"}, {Address: "c"}})
	const workers, calls = 8, 30
	start := make(chan struct{})
	results := make(chan string, workers*calls)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			<-start
			for range calls {
				results <- s.Select().Address
			}
		})
	}
	close(start)
	wg.Wait()
	close(results)

	// Goroutines can finish out of order, but each full cycle visits every server once.
	counts := make(map[string]int)
	for address := range results {
		counts[address]++
	}
	const perServer = workers * calls / 3
	assert.Equal(t, map[string]int{"a": perServer, "b": perServer, "c": perServer}, counts)
}

func TestSelectInvalidConfiguration(t *testing.T) {
	// NewSelector currently accepts both inputs; the first Select panics.
	t.Run("no backends", func(t *testing.T) {
		s := NewSelector("round_robin", nil)
		assert.Panics(t, func() { s.Select() })
	})
	t.Run("unknown algorithm", func(t *testing.T) {
		s := NewSelector("unknown", []backend.Server{{Address: "a"}})
		assert.Panics(t, func() { s.Select() })
	})
}
