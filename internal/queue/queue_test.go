package queue

import (
	"sync"
	"testing"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

// fakeSender simulates behavior for testing
type fakeSender struct {
	mu       sync.Mutex
	calls    int
	profiles []*storage.Profile
}

func (f *fakeSender) GetPendingProfiles() []*storage.Profile { return f.profiles }

func (f *fakeSender) SendConnectionRequest(p *storage.Profile) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls < 3 {
		return &errSimulated{"transient error"}
	}
	// mark contacted to simulate success
	p.MarkContacted()
	return nil
}

type errSimulated struct{ s string }

func (e *errSimulated) Error() string { return e.s }

func TestQueueRetries(t *testing.T) {
	p := &storage.Profile{URL: "http://example.com/test", Name: "Test User"}
	fs := &fakeSender{profiles: []*storage.Profile{p}}
	var events []interface{}
	q := New(fs, func(ev interface{}) { events = append(events, ev) })
	q.StartWorkers(1)
	job := q.Enqueue(p.URL)

	// wait for completion with timeout
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		j, _ := q.Get(job.ID)
		if j.Status == JobSuccess {
			if j.Attempts != 3 {
				t.Fatalf("expected 3 attempts, got %d", j.Attempts)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("job did not succeed in time, events: %v", events)
}
