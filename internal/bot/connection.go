package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

// SendConnectionRequest sends a connection request with a note
func (b *Bot) SendConnectionRequest(profile *storage.Profile) error {
	// Check daily limit
	if b.sentToday >= b.config.DailyLimit {
		return fmt.Errorf("daily limit reached (%d)", b.config.DailyLimit)
	}

	log.Printf("Sending connection request to: %s (%s)", profile.Name, profile.URL)

	// Navigate to profile
	b.page.MustNavigate(profile.URL)
	b.humanBehavior.RandomDelay(3000, 5000)

	// Random scroll to simulate reading profile
	b.humanBehavior.RandomScroll()
	b.humanBehavior.RandomDelay(2000, 4000)

	// Find and click Connect button
	connectBtn, err := b.page.Timeout(5 * time.Second).Element("button:has-text('Connect')")
	if err != nil {
		return fmt.Errorf("connect button not found - might already be connected")
	}

	b.humanBehavior.HumanClick(connectBtn)
	b.humanBehavior.RandomDelay(1000, 2000)

	// Prepare personalized note
	note := FormatMessage(b.config.MessageTemplate, profile.Name)

	// Check if note dialog appears
	addNoteBtn, err := b.page.Timeout(3 * time.Second).Element("button[aria-label*='Add a note']")
	if err == nil && note != "" {
		// Click Add a note
		b.humanBehavior.HumanClick(addNoteBtn)
		b.humanBehavior.RandomDelay(500, 1000)

		// Type note
		noteTextarea := b.page.MustElement("textarea[name='message']")
		b.humanBehavior.HumanType(noteTextarea, note)
		b.humanBehavior.RandomDelay(800, 1500)
	}

	// Click Send button
	sendBtn := b.page.MustElement("button[aria-label*='Send']")
	b.humanBehavior.HumanClick(sendBtn)
	b.humanBehavior.RandomDelay(2000, 3000)

	// Mark profile as contacted
	profile.MarkContacted()
	b.sentToday++

	// Save updated profile data
	if err := b.profileStore.Save(); err != nil {
		log.Printf("Warning: Could not save profiles: %v", err)
	}

	log.Printf("Connection request sent successfully (%d/%d today)", b.sentToday, b.config.DailyLimit)

	return nil
}

// GetPendingProfiles returns profiles that haven't been contacted yet
func (b *Bot) GetPendingProfiles() []*storage.Profile {
	return b.profileStore.GetUncontacted()
}

// GetContactedProfiles returns profiles that have been contacted
func (b *Bot) GetContactedProfiles() []*storage.Profile {
	return b.profileStore.GetContacted()
}

// FormatMessage replaces placeholders in the message template
func FormatMessage(template, name string) string {
	return strings.ReplaceAll(template, "{name}", name)
}
