package slogx

import (
	"log/slog"
)

type HandlerOptions struct {
	slog.HandlerOptions
	Filter FilterFunc
}

type FilterFunc func(record slog.Record) bool
