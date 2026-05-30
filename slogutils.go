package slogutils

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Level       string                                       `yaml:"level,omitempty" json:"level,omitempty"`
	Output      string                                       `yaml:"output,omitempty" json:"output,omitempty"`
	Format      string                                       `yaml:"format,omitempty" json:"format,omitempty"`
	ReplaceAttr func(groups []string, a slog.Attr) slog.Attr `yaml:"replace_attr,omitempty" json:"replate_attr,omitempty"`
}

func Setup(configs []Config) {
	if len(configs) < 1 {
		// Setup default config
		configs = []Config{{}}
	}
	logger := NewLogger(configs)
	slog.SetDefault(logger)
}

func NewLogger(configs []Config) *slog.Logger {
	mh := NewMultiHandler(configs)
	return slog.New(mh)
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unknown log_level %q (use debug, info, warn, error)", s)
	}
}

func newHandler(config Config) slog.Handler {
	level, err := parseLevel(config.Level)
	if err != nil {
		//
	}
	opts := &slog.HandlerOptions{Level: level}
	output := strings.TrimSpace(strings.ToLower(config.Output))
	if output == "" || output == "stdout" || output == "-" {
		return slog.NewTextHandler(os.Stdout, opts)
		// return slog.New(h), func() error { return nil }, nil
	}
	f, err := os.OpenFile(config.Output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		// return nil, nil, fmt.Errorf("open log file: %w", err)

	}
	return slog.NewJSONHandler(f, opts)
}

// multiHandler holds multiple handlers.
type multiHandler struct {
	handlers []slog.Handler
	maxLevel slog.Level
}

// Returns new multiHandler for multiple outputs
func NewMultiHandler(configs []Config) *multiHandler {
	handlers := make([]slog.Handler, 0)
	maxLevel := slog.LevelError
	for _, cfg := range configs {
		handler := newHandler(cfg)
		handlers = append(handlers, handler)
		level, _ := parseLevel(cfg.Level)
		if level < maxLevel {
			maxLevel = level
		}
	}

	return &multiHandler{
		handlers: handlers,
		maxLevel: maxLevel,
	}
}

func (mh *multiHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= mh.maxLevel.Level()
}

// Collect the level, attributes and message in a string and
// write it with the default log.Logger.
// Let the log.Logger handle time and file/line.
func (h *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var err error
	for _, h := range h.handlers {
		if e := h.Handle(ctx, r); e != nil {
			err = e
		}
	}
	return err
}

func (mh *multiHandler) WithAttrs(as []slog.Attr) slog.Handler {
	newH := make([]slog.Handler, 0)
	for _, h := range mh.handlers {
		newH = append(newH, h.WithAttrs(as))
	}
	return &multiHandler{maxLevel: mh.maxLevel, handlers: newH}
}

func (mh *multiHandler) WithGroup(name string) slog.Handler {
	newH := make([]slog.Handler, 0)
	for _, h := range mh.handlers {
		newH = append(newH, h.WithGroup(name))
	}
	return &multiHandler{maxLevel: mh.maxLevel, handlers: newH}
}
