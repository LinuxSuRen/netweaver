package store

import (
	"encoding/json"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/model"
	"os"
	"path/filepath"
	"sync"
)

type snapshot struct {
	Nodes  map[string]model.Node `json:"nodes"`
	Events []model.Event         `json:"events"`
	Jobs   []model.Job           `json:"jobs"`
}
type Store struct {
	mu     sync.RWMutex
	nodes  map[string]model.Node
	events []model.Event
	jobs   []model.Job
	file   string
}

func New() *Store { return &Store{nodes: map[string]model.Node{}} }
func Open(path string) (*Store, error) {
	s := New()
	s.file = path
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var snap snapshot
	if err = json.Unmarshal(b, &snap); err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	if snap.Nodes != nil {
		s.nodes = snap.Nodes
	}
	s.events = snap.Events
	s.jobs = snap.Jobs
	return s, nil
}
func (s *Store) persistLocked() error {
	if s.file == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.file), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(snapshot{Nodes: s.nodes, Events: s.events, Jobs: s.jobs}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.file)
}
func (s *Store) Upsert(n model.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nodes[n.ID] = n
	_ = s.persistLocked()
}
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
	_ = s.persistLocked()
}
func (s *Store) Events() []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Event(nil), s.events...)
}
func (s *Store) AddJob(j model.Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = append(s.jobs, j)
	_ = s.persistLocked()
}
func (s *Store) Jobs() []model.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Job(nil), s.jobs...)
}
