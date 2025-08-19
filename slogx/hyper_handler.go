package slogx

import (
	"context"
	"errors"
	"log/slog"
	"slices"
)

func NewHyperHandler(opts *HandlerOptions) slog.Handler {
	if opts == nil {
		opts = &HandlerOptions{}
	}
	return &HyperHandler{
		opts: *opts,
	}
}

type HyperHandler struct {
	handlers []slog.Handler
	opts     HandlerOptions
}

func (h *HyperHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *HyperHandler) Handle(ctx context.Context, record slog.Record) error {
	if h.opts.Filter != nil {
		if !h.opts.Filter(record) {
			return nil
		}
	}
	var errs []error
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			err := handler.Handle(ctx, record.Clone())
			if err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (h *HyperHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := slices.Collect(func(yield func(slog.Handler) bool) {
		for _, handler := range h.handlers {
			if !yield(handler.WithAttrs(attrs)) {
				return
			}
		}
	})
	return &HyperHandler{
		handlers: handlers,
	}
}

func (h *HyperHandler) WithGroup(name string) slog.Handler {
	handlers := slices.Collect(func(yield func(slog.Handler) bool) {
		for _, handler := range h.handlers {
			if !yield(handler.WithGroup(name)) {
				return
			}
		}
	})
	return &HyperHandler{
		handlers: handlers,
	}
}
