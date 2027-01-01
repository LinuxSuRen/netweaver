package store

import (
	"github.com/linuxsuren/netweaver/internal/model"
	"path/filepath"
	"testing"
	"time"
)

func TestPersistentStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Upsert(model.Node{ID: "n1", Address: "127.0.0.1", LastSeen: time.Now().UTC()})
	s.Emit(model.Event{Level: "info", Message: "saved"})
	s.AddJob(model.Job{ID: "j1", Status: "finished"})
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Topology().Nodes) != 1 || len(reopened.Events()) != 1 || len(reopened.Jobs()) != 1 {
		t.Fatalf("state not restored")
	}
}
