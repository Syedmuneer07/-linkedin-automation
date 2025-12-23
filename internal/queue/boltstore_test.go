package queue

import (
	"path/filepath"
	"testing"
	"time"
)

func TestBoltStore_SaveGetList(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "jobs.db")
	s, err := NewBoltStore(p)
	if err != nil {
		t.Fatalf("open bolt: %v", err)
	}
	defer s.Close()
	j := &Job{ID: "j1", URL: "u", Status: JobPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.SaveJob(j); err != nil {
		t.Fatalf("save job: %v", err)
	}
	got, err := s.GetJob("j1")
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if got.ID != j.ID || got.URL != j.URL {
		t.Fatalf("mismatch: %v vs %v", got, j)
	}
	all, err := s.ListJobs()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 job, got %d", len(all))
	}
	// reopen DB to ensure persistence
	s.Close()
	s2, err := NewBoltStore(p)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	all2, err := s2.ListJobs()
	if err != nil {
		t.Fatalf("list2: %v", err)
	}
	if len(all2) != 1 {
		t.Fatalf("expected 1 job after reopen, got %d", len(all2))
	}
}
