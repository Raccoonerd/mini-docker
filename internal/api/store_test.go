package api

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestStoreConcurrent(t *testing.T) {
	s := newStore()
	want := 100

	var wg sync.WaitGroup
	for i := range want {
		wg.Go(func() {
			id := fmt.Sprint(i)
			s.add(Container{ID: id})
			_, ok := s.get(id)
			if !ok {
				t.Errorf("Container %q didnt save", id)
			}
		})
	}
	wg.Wait()

	if got := len(s.list()); got != want {
		t.Errorf("len(list()) = %d, want %d", got, want)
	}
}

func TestStoreListOrder(t *testing.T) {
	s := newStore()
	now := time.Now()
	n := 100

	for i := n - 1; i >= 0; i-- {
		s.add(Container{
			ID:        fmt.Sprint(i),
			CreatedAt: now.Add(time.Duration(i) * time.Second),
		})
	}

	for i, c := range s.list() {
		if want := fmt.Sprint(i); c.ID != want {
			t.Errorf("list()[%d].ID = %q, want %q", i, c.ID, want)
		}
	}
}
