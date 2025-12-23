package queue

import "github.com/Syedmuneer07/linkedin-automation/internal/storage"

// JobStore abstracts persistence for jobs
type JobStore interface {
	SaveJob(*Job) error
	GetJob(id string) (*Job, error)
	ListJobs() ([]*Job, error)
	Close() error
	// Optionally: DeleteJob(id string) error
}

// Helper: convert storage.Profile pointer to just ensure import available where needed
var _ = storage.Profile{}
