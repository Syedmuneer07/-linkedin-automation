package bot

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/Syedmuneer07/linkedin-automation/internal/storage"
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
		// Extract clean profile URL
		re := regexp.MustCompile(`https://www\.linkedin\.com/in/[^/\?]+`)
		if matches := re.FindString(href); matches != "" {
			url = matches
		}
	}

	// Extract name
	nameElem, err := element.Element(".entity-result__title-text a span[aria-hidden='true']")
	if err == nil {
		name = strings.TrimSpace(nameElem.MustText())
	}

	// Extract title
	titleElem, err := element.Element(".entity-result__primary-subtitle")
	if err == nil {
		title = strings.TrimSpace(titleElem.MustText())
	}

	return url, name, title
}