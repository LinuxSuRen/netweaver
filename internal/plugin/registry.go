package plugin

import (
	"context"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/model"
	"sort"
	"sync"
)

type Registry struct {
	mu         sync.RWMutex
	extensions map[string]Extension
}

func NewRegistry() *Registry { return &Registry{extensions: map[string]Extension{}} }
func (r *Registry) Register(ext Extension) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := ext.Name()
	if name == "" {
		return fmt.Errorf("plugin name is required")
	}
	if _, ok := r.extensions[name]; ok {
		return fmt.Errorf("plugin %q already registered", name)
	}
	r.extensions[name] = ext
	return nil
}
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.extensions))
	for n := range r.extensions {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
func (r *Registry) Run(ctx context.Context, name string, targets []string, sink EventSink) error {
	r.mu.RLock()
	ext, ok := r.extensions[name]
	r.mu.RUnlock()
	if !ok {
		return fmt.Errorf("plugin %q not found", name)
	}
	return ext.Run(ctx, targets, sink)
}

type ApprovalGate struct {
	Approved bool
	Approver string
	Reason   string
}

func (g ApprovalGate) Validate() error {
	if !g.Approved {
		return fmt.Errorf("explicit approval is required")
	}
	if g.Approver == "" {
		return fmt.Errorf("approver is required")
	}
	if g.Reason == "" {
		return fmt.Errorf("approval reason is required")
	}
	return nil
}

type EventSinkFunc func(model.Event)

func (f EventSinkFunc) Emit(e model.Event) { f(e) }
