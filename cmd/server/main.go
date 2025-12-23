package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Syedmuneer07/linkedin-automation/internal/api"
	"github.com/Syedmuneer07/linkedin-automation/internal/bot"
	"github.com/Syedmuneer07/linkedin-automation/internal/config"
	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	nob := flag.Bool("no-bot", false, "run server without initializing the LinkedIn bot (dev mode)")
	flag.Parse()

	if *nob {
		log.Println("⚠️  Starting server in no-bot dev mode (no LinkedIn integration)")
		// Use a noop sender so queue and API work but SendConnectionRequest will fail safely
		noop := &noopSender{}
		s := api.NewWithSender(noop)
		if err := s.Serve(*addr); err != nil {
			if err.Error() != "http: Server closed" {
				log.Fatalf("server failed: %v", err)
			}
		}
		os.Exit(0)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config invalid: %v", err)
	}

	b, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}

	// We intentionally do not start the bot Run() loop here. The server
	// will expose endpoints to read state and queue connection requests.

	s := api.New(b)
	if err := s.Serve(*addr); err != nil {
		if err.Error() != "http: Server closed" {
			log.Fatalf("server failed: %v", err)
		}
	}

	os.Exit(0)
}

// noopSender implements queue.Sender for dev mode
type noopSender struct{}

func (n *noopSender) GetPendingProfiles() []*storage.Profile { return []*storage.Profile{} }

func (n *noopSender) SendConnectionRequest(p *storage.Profile) error {
	return fmt.Errorf("no bot available in no-bot mode")
}
