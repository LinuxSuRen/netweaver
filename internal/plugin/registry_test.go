package plugin

import (
	"context"
	"github.com/linuxsuren/netweaver/internal/model"
	"testing"
)

type testExt struct{}

func (testExt) Name() string                                   { return "test" }
func (testExt) Run(context.Context, []string, EventSink) error { return nil }
func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(testExt{}); err != nil {
		t.Fatal(err)
	}
	if got := r.Names(); len(got) != 1 || got[0] != "test" {
		t.Fatalf("unexpected names: %v", got)
	}
	if err := r.Run(context.Background(), "test", nil, EventSinkFunc(func(model.Event) {})); err != nil {
		t.Fatal(err)
	}
}
func TestApprovalGate(t *testing.T) {
	if (ApprovalGate{}).Validate() == nil {
		t.Fatal("expected approval failure")
	}
	if err := (ApprovalGate{Approved: true, Approver: "operator", Reason: "maintenance"}).Validate(); err != nil {
		t.Fatal(err)
	}
}
