package bot

import "testing"

func TestFormatMessage(t *testing.T) {
	tmpl := "Hi {name}, I'd like to connect"
	out := FormatMessage(tmpl, "Alice")
	if out != "Hi Alice, I'd like to connect" {
		t.Fatalf("unexpected message: %s", out)
	}

	// Empty name should leave placeholder replaced with empty string
	out2 := FormatMessage(tmpl, "")
	if out2 != "Hi , I'd like to connect" {
		t.Fatalf("unexpected message for empty name: %s", out2)
	}
}
