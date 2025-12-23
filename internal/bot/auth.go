package bot

import (
	"fmt"
	"log"
	"time"

	"github.com/go-rod/rod/lib/proto"
)

// Login performs human-like login to LinkedIn
func (b *Bot) Login() error {
	log.Println("Navigating to LinkedIn login page...")
	b.page.MustNavigate("https://www.linkedin.com/login")
	b.humanBehavior.RandomDelay(2000, 3000)

	// Type email with realistic timing
	emailInput := b.page.MustElement("#username")
	b.humanBehavior.HumanType(emailInput, b.config.Email)
	b.humanBehavior.RandomDelay(500, 1000)

	// Type password
	passwordInput := b.page.MustElement("#password")
	b.humanBehavior.HumanType(passwordInput, b.config.Password)
	b.humanBehavior.RandomDelay(800, 1500)

	// Random mouse movement before clicking
	b.humanBehavior.RandomMouseMovement()
	b.humanBehavior.RandomDelay(300, 700)

	// Click sign in button
	signInBtn := b.page.MustElement("button[type='submit']")
	b.humanBehavior.HumanClick(signInBtn)

	// Wait for navigation
	b.humanBehavior.RandomDelay(3000, 5000)

	// Check for security checkpoint
	if b.detectSecurityCheckpoint() {
		return fmt.Errorf("security checkpoint detected - manual intervention required")
	}

	// Verify login success
	_, err := b.page.Timeout(10 * time.Second).Element("input[placeholder*='Search']")
	if err != nil {
		return fmt.Errorf("login failed: could not find search bar")
	}

	log.Println("Login successful")

	// Save session
	if err := b.SaveSession(); err != nil {
		log.Printf("Warning: Could not save session: %v", err)
	}

	return nil
}

// RestoreSession attempts to restore a saved session
func (b *Bot) RestoreSession() error {
	cookies, err := b.sessionStore.Load()
	if err != nil {
		return fmt.Errorf("no saved session found: %w", err)
	}

	// Set cookies
	for _, cookie := range cookies {
		param := &proto.NetworkCookieParam{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			Expires:  cookie.Expires,
			HTTPOnly: cookie.HTTPOnly,
			Secure:   cookie.Secure,
			SameSite: cookie.SameSite,
		}
		b.page.MustSetCookies(param)
	}

	// Navigate to feed to verify session
	b.page.MustNavigate("https://www.linkedin.com/feed/")
	b.humanBehavior.RandomDelay(2000, 3000)

	// Check if logged in
	_, err = b.page.Timeout(5 * time.Second).Element("input[placeholder*='Search']")
	if err != nil {
		return fmt.Errorf("session invalid")
	}

	log.Println("Session restored successfully")
	return nil
}

// SaveSession saves current session cookies
func (b *Bot) SaveSession() error {
	cookies := b.page.MustCookies([]string{"https://www.linkedin.com"}...)
	return b.sessionStore.Save(cookies)
}

// detectSecurityCheckpoint checks for 2FA or CAPTCHA
func (b *Bot) detectSecurityCheckpoint() bool {
	checkpoints := []string{
		"input[id*='verification']",
		"input[name*='pin']",
		"#captcha",
		"iframe[title*='recaptcha']",
	}

	for _, selector := range checkpoints {
		if b.page.Timeout(2 * time.Second).MustHas(selector) {
			log.Printf("Security checkpoint detected: %s", selector)
			return true
		}
	}

	return false
}
