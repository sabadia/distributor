package postgres_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/postgres"
	"github.com/sabadia/distributor/api/internal/postgres/pgtest"
)

// Stock and invoice checks hold only if one document is built at a time per tenant.
func TestPostingIsOneAtATimePerTenant(t *testing.T) {
	t.Parallel()
	_, appURL := pgtest.New(t)
	pool, err := postgres.Open(t.Context(), appURL)
	must(t, err)
	t.Cleanup(pool.Close)
	store := postgres.NewBookStore(pool)

	tenant, stop := uuid.New(), errors.New("save nothing")
	var inside atomic.Int32
	var mu sync.Mutex
	var most int32
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			_, err := store.Post(t.Context(), tenant, uuid.New(), func(books.State) (books.Entry, error) {
				n := inside.Add(1)
				mu.Lock()
				most = max(most, n)
				mu.Unlock()
				time.Sleep(200 * time.Millisecond)
				inside.Add(-1)
				return books.Entry{}, stop
			})
			if !errors.Is(err, stop) {
				t.Errorf("post: %v", err)
			}
		})
	}
	wg.Wait()
	if most != 1 {
		t.Fatalf("%d documents were being built at once", most)
	}
}
