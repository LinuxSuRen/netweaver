package store

import (
	"github.com/linuxsuren/netweaver/internal/model"
	"sync"
)

type Store struct {
	mu     sync.RWMutex
	nodes  map[string]model.Node
	events []model.Event
	jobs   []model.Job
}

func New() *Store                    { return &Store{nodes: map[string]model.Node{}} }
func (s *Store) Upsert(n model.Node) { s.mu.Lock(); defer s.mu.Unlock(); s.nodes[n.ID] = n }
func (s *Store) Topology() model.Topology {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := model.Topology{Nodes: make([]model.Node, 0, len(s.nodes))}
	for _, n := range s.nodes {
		out.Nodes = append(out.Nodes, n)
	}
	return out
}
func (s *Store) Emit(e model.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
	if len(s.events) > 1000 {
		s.events = s.events[len(s.events)-1000:]
	}
}
func (s *Store) Events() []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Event(nil), s.events...)
}
func (s *Store) AddJob(j model.Job) { s.mu.Lock(); defer s.mu.Unlock(); s.jobs = append(s.jobs, j) }
func (s *Store) Jobs() []model.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Job(nil), s.jobs...)
}
