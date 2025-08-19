package slogx

import (
	"context"
	"log/slog"

	"github.com/slack-go/slack"
)

func NewSlackHandler(webhookURL string, opts *HandlerOptions) slog.Handler {
	if opts == nil {
		opts = &HandlerOptions{}
	}
	return &SlackHandler{
		webhookURL: webhookURL,
		opts:       *opts,
	}
}

type SlackHandler struct {
	webhookURL string
	opts       HandlerOptions
	groups     []string
}

func (h *SlackHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *SlackHandler) Handle(ctx context.Context, record slog.Record) error {
	if h.opts.Filter != nil {
		if !h.opts.Filter(record) {
			return nil
		}
	}
	return nil
}

func (h *SlackHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *SlackHandler) WithGroup(name string) slog.Handler {
	h.groups = append(h.groups, name)
	return h
}

func (h *SlackHandler) sendWebhookMessage(ctx context.Context, msg *slack.WebhookMessage) error {
	slack.PostWebhookContext(ctx, h.webhookURL, msg)
	return nil
}
