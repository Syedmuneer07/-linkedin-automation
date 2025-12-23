package storage

import (
	"path/filepath"
	"testing"

	"github.com/go-rod/rod/lib/proto"
)

func TestSessionStore_SaveLoadAndValidity(t *testing.T) {
	tDir := t.TempDir()
	file := filepath.Join(tDir, "session.json")

	ss := NewSessionStore(file)
	cookies := []*proto.NetworkCookie{
		{
			Name:     "li_at",
			Value:    "secrettoken",
			Domain:   ".linkedin.com",
			Path:     "/",
			Expires:  32503680000, // year 3000
			HTTPOnly: true,
			Secure:   true,
		},
	}

	if err := ss.Save(cookies); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	ss2 := NewSessionStore(file)
	loaded, err := ss2.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded) != 1 || loaded[0].Name != "li_at" {
		t.Fatalf("unexpected cookies loaded: %#v", loaded)
	}

	if !ss2.Exists() {
		t.Fatalf("expected session file to exist")
	}

	valid, err := ss2.IsValid()
	if err != nil {
		t.Fatalf("IsValid returned error: %v", err)
	}
	if !valid {
		t.Fatalf("expected session to be valid")
	}
}
