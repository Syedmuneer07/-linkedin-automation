package bot

import "testing"

func TestParseProfileFromStrings(t *testing.T) {
	href := "https://www.linkedin.com/in/jdoe/"
	name := " John Doe "
	title := " Senior Engineer "

	url, n, tt := parseProfileFromStrings(href, name, title)

	if url != "https://www.linkedin.com/in/jdoe" {
		t.Fatalf("unexpected url: %s", url)
	}

	if n != "John Doe" {
		t.Fatalf("unexpected name: %s", n)
	}

	if tt != "Senior Engineer" {
		t.Fatalf("unexpected title: %s", tt)
	}

	// Test href with query params
	href2 := "https://www.linkedin.com/in/jdoe?trk=public_profile"
	url2, _, _ := parseProfileFromStrings(href2, "", "")
	if url2 != "https://www.linkedin.com/in/jdoe" {
		t.Fatalf("unexpected url with query: %s", url2)
	}
}
