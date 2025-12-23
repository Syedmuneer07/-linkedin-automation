package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
	"github.com/go-rod/rod"
)

// SearchProfiles searches for profiles by criteria
func (b *Bot) SearchProfiles(keywords, location string, maxPages int) ([]*storage.Profile, error) {
	log.Printf("Searching for profiles: keywords='%s', location='%s'", keywords, location)

	// Build search URL
	searchURL := fmt.Sprintf(
		"https://www.linkedin.com/search/results/people/?keywords=%s&origin=SWITCH_SEARCH_VERTICAL",
		strings.ReplaceAll(keywords, " ", "%20"),
	)

	if location != "" {
		searchURL += fmt.Sprintf("&geoUrn=%%5B%s%%5D", location)
	}

	b.page.MustNavigate(searchURL)
	b.humanBehavior.RandomDelay(3000, 5000)

	var foundProfiles []*storage.Profile
	seenURLs := make(map[string]bool)

	for page := 0; page < maxPages; page++ {
		log.Printf("Processing search results page %d", page+1)

		// Wait for results to load
		b.humanBehavior.RandomDelay(2000, 3000)

		// Extract profile links
		results := b.page.MustElements(".reusable-search__result-container")
		log.Printf("Found %d results on page %d", len(results), page+1)

		for _, result := range results {
			profileURL, name, title := b.extractProfileData(result)

			if profileURL == "" || seenURLs[profileURL] {
				continue
			}

			seenURLs[profileURL] = true

			profile := storage.NewProfile(profileURL, name, title)
			foundProfiles = append(foundProfiles, profile)
			b.profileStore.Add(profile)

			// Random delay between processing profiles
			b.humanBehavior.RandomDelay(100, 300)
		}

		// Check for next page button
		if page < maxPages-1 {
			nextBtn, err := b.page.Timeout(2 * time.Second).Element("button[aria-label='Next']")
			if err != nil || nextBtn.MustAttribute("disabled") != nil {
				log.Println("No more pages available")
				break
			}

			// Click next page
			b.humanBehavior.HumanClick(nextBtn)
			b.humanBehavior.RandomDelay(3000, 5000)

			// Random scroll
			b.humanBehavior.RandomScroll()
		}
	}

	log.Printf("Search complete: found %d unique profiles", len(foundProfiles))

	// Save profiles to disk
	if err := b.profileStore.Save(); err != nil {
		log.Printf("Warning: Could not save profiles: %v", err)
	}

	return foundProfiles, nil
}

// extractProfileData extracts profile information from search result
func (b *Bot) extractProfileData(element *rod.Element) (url, name, title string) {
	// Extract profile URL
	linkElem, err := element.Element("a.app-aware-link")
	if err == nil {
		href := linkElem.MustProperty("href").String()
		// Use testable parser for the strings
		u, n, t := parseProfileFromStrings(href, "", "")
		url = u
		name = n
		title = t
	}

	// Extract name
	nameElem, err := element.Element(".entity-result__title-text a span[aria-hidden='true']")
	if err == nil {
		nameText := strings.TrimSpace(nameElem.MustText())
		_, n, _ := parseProfileFromStrings("", nameText, "")
		name = n
	}

	// Extract title
	titleElem, err := element.Element(".entity-result__primary-subtitle")
	if err == nil {
		titleText := strings.TrimSpace(titleElem.MustText())
		_, _, t := parseProfileFromStrings("", "", titleText)
		title = t
	}

	return url, name, title
}

// parseProfileFromStrings is a small, testable helper that extracts the canonical
// LinkedIn profile URL and normalizes name/title strings. It accepts any of the
// three fields; callers can pass only the ones they have.
func parseProfileFromStrings(href, nameText, titleText string) (url, name, title string) {
	// Extract clean profile URL (robust to trailing slashes and query params)
	if href != "" {
		clean := strings.Split(href, "?")[0]
		clean = strings.TrimSuffix(clean, "/")
		if strings.HasPrefix(clean, "https://www.linkedin.com/in/") {
			url = clean
		}
	}

	if nameText != "" {
		name = strings.TrimSpace(nameText)
	}

	if titleText != "" {
		title = strings.TrimSpace(titleText)
	}

	return
}
