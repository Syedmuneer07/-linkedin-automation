package api

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/bot"
	"github.com/Syedmuneer07/linkedin-automation/internal/queue"
	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

//go:embed static/*
var staticFiles embed.FS

// Server provides HTTP endpoints to interact with the Bot
type Server struct {
	Bot         *bot.Bot
	queue       *queue.Queue
	broadcaster *Broadcaster
}

func New(b *bot.Bot) *Server {
	return NewWithSender(b)
}

// NewWithSender creates a server with a custom Sender (useful for testing)
func NewWithSender(sender queue.Sender) *Server {
	b := NewBroadcaster()
	// Determine DB path from env var or default to data/jobs.db
	dbPath := os.Getenv("JOB_DB_PATH")
	if dbPath == "" {
		dbPath = "data/jobs.db"
	}
	var store queue.JobStore
	bs, err := queue.NewBoltStore(dbPath)
	if err != nil {
		// fallback to in-memory if DB cannot be opened
		store = nil
		log.Printf("warning: could not open jobs DB at %s: %v", dbPath, err)
	} else {
		store = bs
	}
	q := queue.NewWithStore(sender, store, func(ev interface{}) {
		// Convert emitter payload into SSEEvent and broadcast
		se := SSEEvent{Timestamp: time.Now()}
		switch m := ev.(type) {
		case map[string]interface{}:
			if t, ok := m["type"].(string); ok {
				se.Type = t
			}
			if j, ok := m["job"]; ok {
				se.Job = j
			}
			if err, ok := m["error"].(string); ok {
				se.Error = err
			}
		}
		b.Broadcast(se)
	})
	q.StartWorkers(2)
	return &Server{Bot: nil, queue: q, broadcaster: b}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/pending", JWTMiddleware(s.handlePending, false))
	mux.HandleFunc("/api/contacted", JWTMiddleware(s.handleContacted, false))
	mux.HandleFunc("/api/connect", JWTMiddleware(s.handleConnect, true))
	mux.HandleFunc("/api/login", s.handleLogin)
	mux.HandleFunc("/api/jobs", JWTMiddleware(s.handleJobs, true))
	mux.HandleFunc("/api/job", JWTMiddleware(s.handleJobByID, true))
	mux.Handle("/api/events", http.HandlerFunc(s.broadcaster.ServeHTTP))

	// Serve embedded static files from the "static" subdirectory
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(fmt.Errorf("failed to load static assets: %w", err))
	}
	// Backwards compatibility: serve same embedded static assets under /web/ and root /
	mux.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.FS(staticFS))))
	mux.Handle("/", http.FileServer(http.FS(staticFS)))
	return mux
}

func (s *Server) Serve(addr string) error {
	log.Printf("Starting API server on %s", addr)
	h := s.routes()
	srv := &http.Server{
		Addr:         addr,
		Handler:      h,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	return srv.ListenAndServe()
}

// minimalProfile is a lightweight representation returned to the client
type minimalProfile struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Contacted bool   `json:"contacted"`
}

func toModel(p *storage.Profile) minimalProfile {
	return minimalProfile{Name: p.Name, URL: p.URL, Contacted: p.Contacted}
}

func (s *Server) handlePending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	profiles := s.Bot.GetPendingProfiles()
	out := make([]minimalProfile, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, toModel(p))
	}
	json.NewEncoder(w).Encode(out)
}

func (s *Server) handleContacted(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	profiles := s.Bot.GetContactedProfiles()
	out := make([]minimalProfile, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, toModel(p))
	}
	json.NewEncoder(w).Encode(out)
}

type connectReq struct {
	URL string `json:"url"`
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req connectReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	// Ensure profile exists and is pending
	var found bool
	for _, p := range s.queue.PendingProfiles() {
		if p.URL == req.URL {
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "profile not found or already contacted", http.StatusNotFound)
		return
	}

	job := s.queue.Enqueue(req.URL)
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "queued", "job_id": job.ID})
}

// handleJobs returns all jobs
func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	jobs := s.queue.List()
	json.NewEncoder(w).Encode(jobs)
}

// handleJobByID returns a single job based on "id" query param
func (s *Server) handleJobByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	j, ok := s.queue.Get(id)
	if !ok {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(j)
}

// handleLogin issues JWT tokens
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// If ADMIN_USER not set, return not implemented (dev mode)
	adminUser := os.Getenv("ADMIN_USER")
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminUser == "" || adminPass == "" {
		http.Error(w, "auth not configured", http.StatusNotImplemented)
		return
	}
	var cred struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if cred.Username != adminUser || cred.Password != adminPass {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	tok, err := IssueToken(cred.Username, "admin", 24*time.Hour)
	if err != nil {
		http.Error(w, "failed to issue token", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"token": tok})
}
