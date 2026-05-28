package webui

import "testing"

func TestBuildDashboardHTMLIncludesTemplateParts(t *testing.T) {
	html := BuildDashboardHTML("")
	if html == "" {
		t.Fatal("expected html to be non-empty")
	}
	if !contains(html, "MaxPlus Relay") {
		t.Fatal("expected dashboard title to be present")
	}
	if contains(html, "{{CSS}}") || contains(html, "{{JS}}") {
		t.Fatal("expected dashboard template markers to be resolved")
	}
}

func TestBuildDashboardHTMLReplacesApiKey(t *testing.T) {
	html := BuildDashboardHTML("secret-key")
	if contains(html, "{{API_KEY}}") {
		t.Fatal("expected api key placeholder to be replaced")
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || indexOf(s, substr) >= 0
}
