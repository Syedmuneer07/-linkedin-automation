package queue

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

// EmitterFunc is called to broadcast job events
type EmitterFunc func(event interface{})

// Queue manages jobs and workers
// Sender is the minimal interface the queue needs to process jobs
type Sender interface {
	SendConnectionRequest(*storage.Profile) error
	GetPendingProfiles() []*storage.Profile
}

type Queue struct {
	sender  Sender
	store   JobStore
	jobs    map[string]*Job
	mu      sync.RWMutex
	ch      chan *Job
	emitter EmitterFunc
	running int32
	counter uint64
	ctx     context.Context
	cancel  context.CancelFunc
}

// New creates a queue attached to a Bot
func New(sender Sender, emitter EmitterFunc) *Queue {
	return NewWithStore(sender, nil, emitter)
}

// NewWithStore allows injecting a persistent JobStore (optional)
func NewWithStore(sender Sender, store JobStore, emitter EmitterFunc) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &Queue{
		sender:  sender,
		store:   store,
		jobs:    make(map[string]*Job),
		ch:      make(chan *Job, 100),
		emitter: emitter,
		ctx:     ctx,
		cancel:  cancel,
	}
	// Load existing jobs from store, if available
	if store != nil {
		if js, err := store.ListJobs(); err == nil {
			for _, j := range js {
				q.jobs[j.ID] = j
				// Requeue pending or running jobs
				if j.Status == JobPending || j.Status == JobRunning {
					q.ch <- j
				}
			}
		}
	}
	return q
}

// Enqueue adds a job for a profile URL
func (q *Queue) Enqueue(url string) *Job {
	id := q.makeID()
	now := time.Now()
	job := &Job{ID: id, URL: url, Status: JobPending, Attempts: 0, MaxTries: 3, CreatedAt: now, UpdatedAt: now}
	q.mu.Lock()
	q.jobs[id] = job
	q.mu.Unlock()
	// Persist
	if q.store != nil {
		_ = q.store.SaveJob(job)
	}
	q.emit(map[string]interface{}{"type": "queued", "job": job})
	q.ch <- job
	return job
}

// makeID returns a basic unique id
func (q *Queue) makeID() string {
	n := atomic.AddUint64(&q.counter, 1)
	return fmt.Sprintf("job-%d-%d", time.Now().UnixNano(), n)
}

// Get returns job by id
func (q *Queue) Get(id string) (*Job, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	j, ok := q.jobs[id]
	return j, ok
}

// List returns all jobs
func (q *Queue) List() []*Job {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]*Job, 0, len(q.jobs))
	for _, j := range q.jobs {
		out = append(out, j)
	}
	return out
}

// PendingProfiles returns pending profiles from the sender
func (q *Queue) PendingProfiles() []*storage.Profile {
	return q.sender.GetPendingProfiles()
}

// StartWorkers starts n worker goroutines
func (q *Queue) StartWorkers(n int) {
	if !atomic.CompareAndSwapInt32(&q.running, 0, 1) {
		return
	}
	for i := 0; i < n; i++ {
		go q.worker(i)
	}
}

// Stop stops the queue workers
func (q *Queue) Stop() {
	q.cancel()
}

func (q *Queue) worker(id int) {
	for {
		select {
		case <-q.ctx.Done():
			return
		case job := <-q.ch:
			q.process(job)
		}
	}
}

func (q *Queue) process(job *Job) {
	q.updateStatus(job, JobRunning, "")
	q.emit(map[string]interface{}{"type": "started", "job": job})

	// Find profile
	var profile *storage.Profile
	for _, p := range q.sender.GetPendingProfiles() {
		if p.URL == job.URL {
			profile = p
			break
		}
	}
	if profile == nil {
		q.updateStatus(job, JobFailed, "profile not found or already contacted")
		q.emit(map[string]interface{}{"type": "failed", "job": job})
		return
	}

	// Attempt to send
	var lastErr error
	for job.Attempts = 1; job.Attempts <= job.MaxTries; job.Attempts++ {
		if err := q.sender.SendConnectionRequest(profile); err != nil {
			lastErr = err
			job.Error = err.Error()
			job.UpdatedAt = time.Now()
			q.emit(map[string]interface{}{"type": "retry", "job": job, "error": err.Error(), "attempt": job.Attempts})
			// Exponential backoff
			time.Sleep(time.Duration(job.Attempts*2) * time.Second)
			continue
		}
		// success
		q.updateStatus(job, JobSuccess, "")
		q.emit(map[string]interface{}{"type": "success", "job": job})
		return
	}

	// All attempts failed
	if lastErr == nil {
		lastErr = errors.New("unknown error")
	}
	q.updateStatus(job, JobFailed, lastErr.Error())
	q.emit(map[string]interface{}{"type": "failed", "job": job, "error": lastErr.Error()})
}

func (q *Queue) updateStatus(job *Job, status JobStatus, errMsg string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	job.Status = status
	job.Error = errMsg
	job.UpdatedAt = time.Now()
	if q.store != nil {
		_ = q.store.SaveJob(job)
	}
}

func (q *Queue) emit(e interface{}) {
	if q.emitter != nil {
		// best-effort, do not block queue processing
		go q.emitter(e)
	}
}
