package storage

import (
	"encoding/json"
	"os"
	"sync"
)

// Profile represents a LinkedIn profile and its contact state
type Profile struct {
	URL       string `json:"url"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	Contacted bool   `json:"contacted"`
}

// NewProfile constructs a new Profile
func NewProfile(url, name, title string) *Profile {
	return &Profile{URL: url, Name: name, Title: title}
}

// MarkContacted marks a profile as contacted
func (p *Profile) MarkContacted() {
	p.Contacted = true
}

// ProfileStore manages persistence of profiles
type ProfileStore struct {
	filename string
	profiles []*Profile
	mu       sync.Mutex
}

// NewProfileStore creates a new profile store
func NewProfileStore(filename string) *ProfileStore {
	return &ProfileStore{filename: filename, profiles: []*Profile{}}
}

// Load loads profiles from disk (no-op when file does not exist)
func (ps *ProfileStore) Load() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	data, err := os.ReadFile(ps.filename)
	if err != nil {
		if os.IsNotExist(err) {
			ps.profiles = []*Profile{}
			return nil
		}
		return err
	}

	var profiles []*Profile
	if err := json.Unmarshal(data, &profiles); err != nil {
		return err
	}

	ps.profiles = profiles
	return nil
}

// Save persists profiles to disk
func (ps *ProfileStore) Save() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	data, err := json.MarshalIndent(ps.profiles, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(ps.filename, data, 0644)
}

// Add adds a profile if it does not already exist
func (ps *ProfileStore) Add(p *Profile) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for _, existing := range ps.profiles {
		if existing.URL == p.URL {
			return
		}
	}

	ps.profiles = append(ps.profiles, p)
}

// GetUncontacted returns profiles that have not been contacted yet
func (ps *ProfileStore) GetUncontacted() []*Profile {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	var res []*Profile
	for _, p := range ps.profiles {
		if !p.Contacted {
			res = append(res, p)
		}
	}
	return res
}

// GetContacted returns profiles that have been contacted
func (ps *ProfileStore) GetContacted() []*Profile {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	var res []*Profile
	for _, p := range ps.profiles {
		if p.Contacted {
			res = append(res, p)
		}
	}
	return res
}
