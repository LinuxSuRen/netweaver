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
	Nodes  map[string]model.Node  `json:"nodes"`
	Events []model.Event          `json:"events"`
	Jobs   []model.Job            `json:"jobs"`
	Agents map[string]model.Agent `json:"agents"`
}
type Store struct {
	mu     sync.RWMutex
	nodes  map[string]model.Node
	events []model.Event
	jobs   []model.Job
	agents map[string]model.Agent
	file   string
}

func New() *Store { return &Store{nodes: map[string]model.Node{}, agents: map[string]model.Agent{}} }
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
	if snap.Agents != nil {
		s.agents = snap.Agents
	}
	s.events = snap.Events
	s.jobs = snap.Jobs
	return s, nil
}
func (s *Store) persistLocked() error {
	if s.file == "" {
		return nil
	}
	if dir := filepath.Dir(s.file); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(snapshot{Nodes: s.nodes, Events: s.events, Jobs: s.jobs, Agents: s.agents}, "", "  ")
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
func (s *Store) RegisterAgent(a model.Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.agents[a.ID]; ok {
		return fmt.Errorf("agent %q already registered", a.ID)
	}
	s.agents[a.ID] = a
	return s.persistLocked()
}
func (s *Store) Agents() []model.Agent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		out = append(out, a)
	}
	return out
}
