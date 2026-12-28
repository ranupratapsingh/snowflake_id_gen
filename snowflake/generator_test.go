package snowflake

import (
	"sync"
	"testing"
)

// The first calls arrive together, so they race to create the node.
// Run with -race.
func TestConcurrentFirstUseGeneratesUniqueIDs(t *testing.T) {
	const workers, perWorker = 100, 100

	ids := make(chan int64, workers*perWorker)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range perWorker {
				ids <- GenerateInt64()
			}
		}()
	}
	close(start)
	wg.Wait()
	close(ids)

	seen := make(map[int64]bool, workers*perWorker)
	duplicates := 0
	for id := range ids {
		if seen[id] {
			duplicates++
		}
		seen[id] = true
	}
	if duplicates > 0 {
		t.Errorf("got %d duplicate IDs", duplicates)
	}
}
