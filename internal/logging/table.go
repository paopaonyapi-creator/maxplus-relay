package logging

import (
	"fmt"
	"strings"

	"github.com/maxplus/relay/internal/circuit"
	"github.com/maxplus/relay/internal/endpoint"
)

func (l *Logger) Banner(addr string, endpointCount, healthyCount, groupCount, aliasCount int) {
	ascii := []string{
		` ███╗   ███╗ █████╗ ██╗  ██╗██████╗ ██╗     ██╗   ██╗███████╗`,
		` ████╗ ████║██╔══██╗╚██╗██╔╝██╔══██╗██║     ██║   ██║██╔════╝`,
		` ██╔████╔██║███████║ ╚███╔╝ ██████╔╝██║     ██║   ██║███████╗`,
		` ██║╚██╔╝██║██╔══██║ ██╔██╗ ██╔═══╝ ██║     ██║   ██║╚════██║`,
		` ██║ ╚═╝ ██║██║  ██║██╔╝ ██╗██║     ███████╗╚██████╔╝███████║`,
		` ╚═╝     ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝╚═╝     ╚══════╝ ╚═════╝ ╚══════╝`,
	}

	fmt.Println()
	for _, line := range ascii {
		fmt.Printf("  %s%s%s\n", colorCyan, line, colorReset)
	}
	fmt.Printf("  %s%s━━━ R E L A Y ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ v1.0.0 ━━━%s\n", colorDim, colorCyan, colorReset)
	fmt.Println()

	width := 53
	topBorder := "  " + colorCyan + "┌" + strings.Repeat("─", width) + "┐" + colorReset
	botBorder := "  " + colorCyan + "└" + strings.Repeat("─", width) + "┘" + colorReset

	fmt.Println(topBorder)
	l.bannerLine(width, fmt.Sprintf("Listening on  %s%shttp://%s%s", colorBold, colorGreen, addr, colorReset))
	l.bannerLine(width, fmt.Sprintf("Dashboard     %shttp://%s/ui%s", colorGreen, addr, colorReset))
	l.bannerLine(width, fmt.Sprintf("Endpoints     %s%d%s configured · %s%d%s healthy",
		colorBold, endpointCount, colorReset, colorGreen, healthyCount, colorReset))
	l.bannerLine(width, fmt.Sprintf("Models        %s%d%s groups · %s%d%s aliases",
		colorBold, groupCount, colorReset, colorBold, aliasCount, colorReset))
	fmt.Println(botBorder)
	fmt.Println()
}

func (l *Logger) bannerLine(width int, content string) {
	visible := stripAnsi(content)
	padding := width - len(visible) - 2
	if padding < 0 {
		padding = 0
	}
	fmt.Printf("  %s│%s %s%s %s│%s\n",
		colorCyan, colorReset,
		content, strings.Repeat(" ", padding),
		colorCyan, colorReset)
}

func (l *Logger) HealthTable(endpoints []*endpoint.Endpoint) {
	fmt.Printf("\n  %-16s %-10s %-10s %-10s %-12s\n",
		"Endpoint", "Status", "Latency", "Circuit", "Last Check")
	fmt.Printf("  %s\n", strings.Repeat("─", 60))

	for _, ep := range endpoints {
		status := ep.Status()
		statusColor := colorGreen
		switch status {
		case endpoint.StatusDegraded:
			statusColor = colorYellow
		case endpoint.StatusDown:
			statusColor = colorRed
		}

		latStr := "---"
		if lat := ep.Latency(); lat > 0 {
			latStr = formatLatency(lat)
		}

		circuitStr := ep.Breaker().State().String()
		circuitColor := colorGreen
		switch ep.Breaker().State() {
		case circuit.StateOpen:
			circuitColor = colorRed
		case circuit.StateHalfOpen:
			circuitColor = colorYellow
		}

		lastCheck := "never"
		if lc := ep.LastCheck(); !lc.IsZero() {
			lastCheck = lc.Format("15:04:05")
		}

		fmt.Printf("  %-16s %s%-10s%s %-10s %s%-10s%s %-12s\n",
			ep.ID,
			statusColor, status.String(), colorReset,
			latStr,
			circuitColor, circuitStr, colorReset,
			lastCheck)
	}
	fmt.Println()
}

func stripAnsi(s string) string {
	result := make([]byte, 0, len(s))
	i := 0
	for i < len(s) {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			if i < len(s) {
				i++
			}
		} else {
			result = append(result, s[i])
			i++
		}
	}
	return string(result)
}
