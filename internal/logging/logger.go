package logging

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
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
	mu       sync.Mutex
	level    string
	format   string
	filePath string
}

func New(cfg config.LoggingConfig) *Logger {
	return &Logger{
		level:    cfg.Level,
		format:   cfg.Format,
		filePath: cfg.File,
	}
}

func (l *Logger) Reload(cfg config.LoggingConfig) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = cfg.Level
	l.format = cfg.Format
	l.filePath = cfg.File
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(str string) string {
	return ansiRegex.ReplaceAllString(str, "")
}

func (l *Logger) writeToFile(str string) {
	l.mu.Lock()
	path := l.filePath
	l.mu.Unlock()

	if path == "" {
		return
	}

	dir := filepath.Dir(path)
	_ = os.MkdirAll(dir, 0755)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	_, _ = f.WriteString(stripANSI(str) + "\n")
}

func (l *Logger) timestamp() string {
	return time.Now().Format("15:04:05")
}

func (l *Logger) Request(reqID, method, path, model string, streaming bool) {
	streamStr := ""
	if streaming {
		streamStr = "  stream=true"
	}
	str := fmt.Sprintf("%s %s← REQ%s  %s%s%s  %s %s  %s%s%s%s",
		l.timestamp(),
		colorCyan, colorReset,
		colorDim, reqID, colorReset,
		method, path,
		colorMagenta+colorBold, model, colorReset,
		streamStr)
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Try(reqID, endpointID string, attempt, maxAttempts int) {
	str := fmt.Sprintf("%s %s  TRY%s  %s%s%s  %s%s%s (attempt %d/%d)",
		l.timestamp(),
		colorDim, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		attempt, maxAttempts)
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Success(reqID, endpointID string, status int, latency time.Duration, streamed bool) {
	streamStr := ""
	if streamed {
		streamStr = " streamed"
	}
	str := fmt.Sprintf("%s %s→ RES%s  %s%s%s  %s%s%s: %s%d %s%s (%s)%s",
		l.timestamp(),
		colorGreen, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		colorGreen, status, http.StatusText(status), colorReset,
		formatLatency(latency),
		streamStr)
	fmt.Println(str)
	l.writeToFile(str)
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
	str := fmt.Sprintf("%s %s  FAIL%s %s%s%s  %s%s%s: %s%s%s%s%s",
		l.timestamp(),
		colorRed, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, epStr, colorReset,
		colorRed, statusStr, err, colorReset,
		latStr)
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Fallback(reqID, fromModel, toModel string) {
	str := fmt.Sprintf("%s %s  FALL%s %s%s%s  %s%s%s → %s%s%s",
		l.timestamp(),
		colorYellow, colorReset,
		colorDim, reqID, colorReset,
		colorMagenta, fromModel, colorReset,
		colorMagenta+colorBold, toModel, colorReset)
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Skip(reqID, endpointID, reason string) {
	str := fmt.Sprintf("%s %s SKIP%s %s%s%s  %s%s%s: %s",
		l.timestamp(),
		colorDim, colorReset,
		colorDim, reqID, colorReset,
		colorBlue, endpointID, colorReset,
		reason)
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Info(format string, args ...any) {
	str := fmt.Sprintf("%s %sINFO%s  %s", l.timestamp(), colorCyan, colorReset, fmt.Sprintf(format, args...))
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Warn(format string, args ...any) {
	str := fmt.Sprintf("%s %sWARN%s  %s", l.timestamp(), colorYellow, colorReset, fmt.Sprintf(format, args...))
	fmt.Println(str)
	l.writeToFile(str)
}

func (l *Logger) Error(format string, args ...any) {
	str := fmt.Sprintf("%s %sERR %s  %s", l.timestamp(), colorRed, colorReset, fmt.Sprintf(format, args...))
	fmt.Println(str)
	l.writeToFile(str)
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
		str := fmt.Sprintf("%s %sDEBG%s  %s", l.timestamp(), colorDim, colorReset, fmt.Sprintf(format, args...))
		fmt.Println(str)
		l.writeToFile(str)
	}
}



