package storage

import (
	"encoding/json"
	"os"

	"github.com/go-rod/rod/lib/proto"
)

// SessionStore manages session cookie persistence
type SessionStore struct {
	filename string
}

// NewSessionStore creates a new session store
func NewSessionStore(filename string) *SessionStore {
	return &SessionStore{
		filename: filename,
	}
}

// Save saves session cookies to disk
func (ss *SessionStore) Save(cookies []*proto.NetworkCookie) error {
	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		return err
	}

	// Use 0600 permissions for security (only owner can read/write)
	return os.WriteFile(ss.filename, data, 0600)
}

// Load loads session cookies from disk
func (ss *SessionStore) Load() ([]*proto.NetworkCookie, error) {
	data, err := os.ReadFile(ss.filename)
	if err != nil {
		return nil, err
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return nil, err
	}

	return cookies, nil
}

// Exists checks if a session file exists
func (ss *SessionStore) Exists() bool {
	_, err := os.Stat(ss.filename)
	return err == nil
}

// Delete removes the session file
func (ss *SessionStore) Delete() error {
	if !ss.Exists() {
		return nil
	}
	return os.Remove(ss.filename)
}

// IsValid checks if the session is still valid (basic check)
// In a real implementation, you might want to check cookie expiration
func (ss *SessionStore) IsValid() (bool, error) {
	cookies, err := ss.Load()
	if err != nil {
		return false, err
	}

	// Check if we have any cookies
	if len(cookies) == 0 {
		return false, nil
	}

	// Check if essential LinkedIn cookies exist
	hasLiAt := false
	for _, cookie := range cookies {
		if cookie.Name == "li_at" {
			hasLiAt = true
			break
		}
	}

	return hasLiAt, nil
}
