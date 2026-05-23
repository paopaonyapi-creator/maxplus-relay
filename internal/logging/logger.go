package logging

import (
	"fmt"
	"net/http"
	"time"

	"github.com/maxplus/relay/internal/config"
)

const (
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorDim     = "\033[2m"
	colorBold    = "\033[1m"
)

type Logger struct {
	level  string
	format string
}

func New(cfg config.LoggingConfig) *Logger {
	return &Logger{
		level:  cfg.Level,
		format: cfg.Format,
	}
}

func (l *Logger) timestamp() string {
	return time.Now().Format("15:04:05")
}

func (l *Logger) Request(reqID, method, path, model string, streaming bool) {
	streamStr := ""
	if streaming {
		streamStr = "  stream=true"
	}
	fmt.Printf("%s %s← REQ%s  %s%s%s  %s %s  %s%s%s%s\n",
		l.timestamp(),
		colorCyan, colorReset,
		colorDim, reqID, colorReset,
		method, path,
		colorMagenta+colorBold, model, colorReset,
		streamStr)
}

func (l *Logger) Try(reqID, endpointID string, attempt, maxAttempts int) {
	fmt.Printf("%s %s  TRY%s  %s%s%s  %s%s%s (attempt %d/%d)\n",
		l.timestamp(),
		colorDim, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		attempt, maxAttempts)
}

func (l *Logger) Success(reqID, endpointID string, status int, latency time.Duration, streamed bool) {
	streamStr := ""
	if streamed {
		streamStr = " streamed"
	}
	fmt.Printf("%s %s→ RES%s  %s%s%s  %s%s%s: %s%d %s%s (%s)%s\n",
		l.timestamp(),
		colorGreen, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		colorGreen, status, http.StatusText(status), colorReset,
		formatLatency(latency),
		streamStr)
}

func (l *Logger) Failure(reqID, endpointID string, status int, err error, latency time.Duration) {
	epStr := endpointID
	if epStr == "" {
		epStr = "router"
	}
	statusStr := ""
	if status > 0 {
		statusStr = fmt.Sprintf("%d ", status)
	}
	latStr := ""
	if latency > 0 {
		latStr = fmt.Sprintf(" (%s)", formatLatency(latency))
	}
	fmt.Printf("%s %s  FAIL%s %s%s%s  %s%s%s: %s%s%s%s%s\n",
		l.timestamp(),
		colorRed, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, epStr, colorReset,
		colorRed, statusStr, err, colorReset,
		latStr)
}

func (l *Logger) Fallback(reqID, fromModel, toModel string) {
	fmt.Printf("%s %s  FALL%s %s%s%s  %s%s%s → %s%s%s\n",
		l.timestamp(),
		colorYellow, colorReset,
		colorDim, reqID, colorReset,
		colorMagenta, fromModel, colorReset,
		colorMagenta+colorBold, toModel, colorReset)
}

func (l *Logger) Skip(reqID, endpointID, reason string) {
	fmt.Printf("%s %s SKIP%s %s%s%s  %s%s%s: %s\n",
		l.timestamp(),
		colorDim, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		reason)
}

func (l *Logger) Info(format string, args ...any) {
	fmt.Printf("%s %sINFO%s  %s\n", l.timestamp(), colorCyan, colorReset, fmt.Sprintf(format, args...))
}

func (l *Logger) Warn(format string, args ...any) {
	fmt.Printf("%s %sWARN%s  %s\n", l.timestamp(), colorYellow, colorReset, fmt.Sprintf(format, args...))
}

func (l *Logger) Error(format string, args ...any) {
	fmt.Printf("%s %sERR %s  %s\n", l.timestamp(), colorRed, colorReset, fmt.Sprintf(format, args...))
}

func formatLatency(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dμs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func (l *Logger) Debug(format string, args ...any) {
	if l.level == "debug" {
		fmt.Printf("%s %sDEBG%s  %s\n", l.timestamp(), colorDim, colorReset, fmt.Sprintf(format, args...))
	}
}

