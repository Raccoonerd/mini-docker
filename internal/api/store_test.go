package api

import (
	"fmt"
	"sync"
	"testing"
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
