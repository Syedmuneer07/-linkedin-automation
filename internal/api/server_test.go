package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/queue"
	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

type testSender struct {
	profiles []*storage.Profile
}

func (t *testSender) GetPendingProfiles() []*storage.Profile         { return t.profiles }
func (t *testSender) SendConnectionRequest(p *storage.Profile) error { p.MarkContacted(); return nil }

func TestLogin(t *testing.T) {
	os.Setenv("ADMIN_USER", "admin")
	os.Setenv("ADMIN_PASSWORD", "pass")
	defer os.Unsetenv("ADMIN_USER")
	defer os.Unsetenv("ADMIN_PASSWORD")

	s := NewWithSender(&testSender{})
	h := s.routes()

	reqBody := map[string]string{"username": "admin", "password": "pass"}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(b))
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != 200 {
		t.Fatalf("expected 200 got %d: %s", rw.Code, rw.Body.String())
	}
	var res map[string]string
	json.NewDecoder(rw.Body).Decode(&res)
	if res["token"] == "" {
		t.Fatalf("expected token")
	}
}

func TestConnectEnqueue(t *testing.T) {
	p := &storage.Profile{URL: "https://example.com/x", Name: "X"}
	ts := &testSender{profiles: []*storage.Profile{p}}
	srv := NewWithSender(ts)
	h := srv.routes()

	// set admin env so JWT middleware is active
	os.Setenv("ADMIN_USER", "u")
	os.Setenv("ADMIN_PASSWORD", "p")
	defer os.Unsetenv("ADMIN_USER")
	defer os.Unsetenv("ADMIN_PASSWORD")

	// login to get token
	cred := map[string]string{"username": "u", "password": "p"}
	cb, _ := json.Marshal(cred)
	r := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(cb))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("login failed: %s", w.Body.String())
	}
	var jr map[string]string
	json.NewDecoder(w.Body).Decode(&jr)
	token := jr["token"]

	// call connect
	creq := map[string]string{"url": p.URL}
	cb2, _ := json.Marshal(creq)
	r2 := httptest.NewRequest(http.MethodPost, "/api/connect", bytes.NewReader(cb2))
	r2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 202 {
		t.Fatalf("connect failed: %d %s", w2.Code, w2.Body.String())
	}
	var res map[string]interface{}
	json.NewDecoder(w2.Body).Decode(&res)
	jid, _ := res["job_id"].(string)
	if jid == "" {
		t.Fatalf("expected job id")
	}

	// wait for job to be processed
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		jreq := httptest.NewRequest(http.MethodGet, "/api/job?id="+jid, nil)
		jreq.Header.Set("Authorization", "Bearer "+token)
		jw := httptest.NewRecorder()
		h.ServeHTTP(jw, jreq)
		if jw.Code == 200 {
			var job queue.Job
			json.NewDecoder(jw.Body).Decode(&job)
			if job.Status == queue.JobSuccess {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("job did not complete")
}

func TestEventsEndpoint(t *testing.T) {
	// smoke test that events endpoint returns stream headers
	ts := &testSender{}
	srv := NewWithSender(ts)
	h := srv.routes()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		// In dev mode (no ADMIN_USER) it should be 200 and streaming
		t.Fatalf("expected 200 got %d", w.Code)
	}
	if w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("unexpected content-type: %s", w.Header().Get("Content-Type"))
	}
	// handler should return when context expires
}
