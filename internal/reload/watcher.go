package reload

import (
	"context"
	"os"
	"time"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/logging"
)

type OnReload func(cfg *config.Config) error

type Watcher struct {
	path     string
	interval time.Duration
	modTime  time.Time
	onReload OnReload
	logger   *logging.Logger
}

func NewWatcher(path string, interval time.Duration, onReload OnReload, logger *logging.Logger) *Watcher {
	var modTime time.Time
	if info, err := os.Stat(path); err == nil {
		modTime = info.ModTime()
	}
	return &Watcher{
		path:     path,
		interval: interval,
		modTime:  modTime,
		onReload: onReload,
		logger:   logger,
	}
}

func (w *Watcher) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.check()
		}
	}
}

func (w *Watcher) check() {
	info, err := os.Stat(w.path)
	if err != nil {
		return
	}

	mt := info.ModTime()
	if !mt.After(w.modTime) {
		return
	}
	w.modTime = mt

	w.logger.Info("config changed, reloading...")

	cfg, err := config.Load(w.path)
	if err != nil {
		w.logger.Error("reload failed (keeping old config): %v", err)
		return
	}

	if err := w.onReload(cfg); err != nil {
		w.logger.Error("reload apply failed: %v", err)
		return
	}

	w.logger.Info("reload OK")
}
