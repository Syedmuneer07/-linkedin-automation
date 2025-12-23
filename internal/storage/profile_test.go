package storage

import (
	"path/filepath"
	"testing"
)

func TestProfileStore_SaveLoadAndQueries(t *testing.T) {
	tDir := t.TempDir()
	file := filepath.Join(tDir, "profiles.json")

	ps := NewProfileStore(file)
	p1 := NewProfile("https://www.linkedin.com/in/jdoe", "John Doe", "Engineer")
	p2 := NewProfile("https://www.linkedin.com/in/asmith", "Alice Smith", "Manager")

	ps.Add(p1)
	ps.Add(p2)
	// Duplicate add should be ignored
	ps.Add(NewProfile("https://www.linkedin.com/in/jdoe", "John Doe", "Engineer"))

	// Mark one as contacted
	p1.MarkContacted()

	if err := ps.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	ps2 := NewProfileStore(file)
	if err := ps2.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(ps2.profiles) != 2 {
		t.Fatalf("expected 2 profiles after load, got %d", len(ps2.profiles))
	}

	uncontacted := ps2.GetUncontacted()
	if len(uncontacted) != 1 {
		t.Fatalf("expected 1 uncontacted profile, got %d", len(uncontacted))
	}

	contacted := ps2.GetContacted()
	if len(contacted) != 1 {
		t.Fatalf("expected 1 contacted profile, got %d", len(contacted))
	}
}
