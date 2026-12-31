package api

import (
	"maps"
	"slices"
	"sync"
)

type store struct {
	mu         sync.Mutex
	containers map[string]Container
}

func newStore() *store {
	s := store{}
	s.containers = make(map[string]Container)
	return &s
}

func (s *store) add(c Container) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.containers[c.ID] = c
}

func (s *store) get(id string) (Container, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.containers[id]
	return c, ok
}

func (s *store) list() []Container {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.containers) != 0 {
		return slices.SortedFunc(maps.Values(s.containers), func(a, b Container) int {
			return a.CreatedAt.Compare(b.CreatedAt)
		})
	}

	return []Container{}
}
func (s *store) markExited(id string, code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.containers[id]
	if !ok {
		return
	}

	c.ExitCode = &code
	c.State = "exited"

	s.containers[id] = c
}
