package bot

import (
	"fmt"
	"log"
	"os"
	"time"
		
	"github.com/go-rod/rod"
	"github.com/Syedmuneer07/linkedin-automation/internal/browser"
	"github.com/Syedmuneer07/linkedin-automation/internal/config"
	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

type Bot struct {
	browser       *rod.Browser
	page          *rod.Page
	config        *config.Config
	sessionStore  *storage.SessionStore
	profileStore  *storage.ProfileStore
	humanBehavior *browser.HumanBehavior
	sentToday     int
	startDate     string
}

func New(cfg *config.Config) (*Bot, error) {
	// Create data directory if not exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Initialize stores
	sessionStore := storage.NewSessionStore(cfg.SessionFile)
	profileStore := storage.NewProfileStore(cfg.ProfilesFile)

	bot := &Bot{
		config:       cfg,
		sessionStore: sessionStore,
		profileStore: profileStore,
		startDate:    time.Now().Format("2006-01-02"),
	}

	// Load existing profiles
	if err := profileStore.Load(); err != nil {
		log.Printf("Warning: Could not load profiles: %v", err)
	}

	return bot, nil
}

func (b *Bot) Run() error {
	log.Println("🚀 Starting LinkedIn Automation Bot...")

	// Initialize browser with stealth
	browserInstance, pageInstance, err := browser.InitStealth(b.config)
	if err != nil {
		return fmt.Errorf("failed to initialize browser: %w", err)
	}
	b.browser = browserInstance
	b.page = pageInstance
	b.humanBehavior = browser.NewHumanBehavior(b.page)

	log.Println("🌐 Browser initialized with stealth mode")

	// Try to restore session
	if err := b.RestoreSession(); err != nil {
		log.Printf("⚠️  Session restoration failed, logging in fresh: %v", err)
		if err := b.Login(); err != nil {
			return fmt.Errorf("login failed: %w", err)
		}
	}

	// Search for profiles
	log.Println("🔍 Starting profile search...")
	profiles, err := b.SearchProfiles(
		b.config.SearchKeywords,
		b.config.SearchLocation,
		b.config.MaxSearchPages,
	)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	uncontactedProfiles := b.profileStore.GetUncontacted()
	log.Printf("📊 Found %d total profiles (%d uncontacted)", len(profiles), len(uncontactedProfiles))

	if len(uncontactedProfiles) == 0 {
		log.Println("✅ No uncontacted profiles found")
		return nil
	}

	// Send connection requests
	log.Println("📤 Starting connection requests...")
	for _, profile := range uncontactedProfiles {
		if b.sentToday >= b.config.DailyLimit {
			log.Printf("⏸️  Daily limit reached (%d/%d)", b.sentToday, b.config.DailyLimit)
			break
		}

		if err := b.SendConnectionRequest(profile); err != nil {
			log.Printf("❌ Failed to send request to %s: %v", profile.Name, err)
			continue
		}

		// Wait between requests (with progress indicator)
		waitSeconds := b.config.MinDelaySeconds + 
			(b.config.MaxDelaySeconds-b.config.MinDelaySeconds)/2
		log.Printf("⏳ Waiting %d seconds before next request...", waitSeconds)
		
		b.humanBehavior.RandomDelay(
			b.config.MinDelaySeconds*1000,
			b.config.MaxDelaySeconds*1000,
		)
	}

	log.Printf("✅ Automation complete! Sent %d connection requests today", b.sentToday)
	return nil
}

func (b *Bot) Close() {
	if b.browser != nil {
		log.Println("🔒 Closing browser...")
		b.browser.MustClose()
	}
}