package admin

import "testing"

func TestResolveTrackURL(t *testing.T) {
	if got := resolveTrackURL("https://jahitin.example/", false, "internal.local", "tok123"); got != "https://jahitin.example/p/tok123" {
		t.Fatalf("resolveTrackURL with APP_URL = %q", got)
	}
	if got := resolveTrackURL("  ", false, "demo.local", "tok123"); got != "http://demo.local/p/tok123" {
		t.Fatalf("resolveTrackURL http fallback = %q", got)
	}
	if got := resolveTrackURL("", true, "demo.local", "tok123"); got != "https://demo.local/p/tok123" {
		t.Fatalf("resolveTrackURL https fallback = %q", got)
	}
}
