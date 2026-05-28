package webui

func BuildDashboardHTML(apiKey string) string {
	html := dashboardHTML
	html = replaceTemplate(html, "{{CSS}}", dashboardCSS)
	html = replaceTemplate(html, "{{JS}}", replaceTemplate(dashboardJS, "{{API_KEY}}", apiKey))
	return html
}

func replaceTemplate(input, key, value string) string {
	if key == "" {
		return input
	}
	return stringReplaceAll(input, key, value)
}

func stringReplaceAll(s, old, new string) string {
	for {
		idx := indexOf(s, old)
		if idx < 0 {
			return s
		}
		s = s[:idx] + new + s[idx+len(old):]
	}
}

func indexOf(s, substr string) int {
	if substr == "" {
		return 0
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

