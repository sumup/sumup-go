package client

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Deprecation describes the dates and links advertised by an API operation.
// Missing dates are zero. Missing links are empty strings.
type Deprecation struct {
	OperationID      string
	DeprecatedAt     time.Time
	SunsetAt         time.Time
	SuccessorVersion string
	Documentation    string
}

// WithDeprecationHandler replaces the default slog warning. Pass nil to disable warnings.
// The handler may run concurrently for different operations.
func WithDeprecationHandler(handler func(context.Context, Deprecation)) ClientOption {
	return func(c *Client) error {
		c.deprecations.handler = handler
		return nil
	}
}

func logDeprecation(ctx context.Context, d Deprecation) {
	attrs := []slog.Attr{slog.String("operation", d.OperationID)}
	if !d.DeprecatedAt.IsZero() {
		attrs = append(attrs, slog.Time("deprecated_at", d.DeprecatedAt))
	}
	if !d.SunsetAt.IsZero() {
		attrs = append(attrs, slog.Time("sunset_at", d.SunsetAt))
	}
	if d.SuccessorVersion != "" {
		attrs = append(attrs, slog.String("successor_version", d.SuccessorVersion))
	}
	if d.Documentation != "" {
		attrs = append(attrs, slog.String("documentation", d.Documentation))
	}
	slog.LogAttrs(ctx, slog.LevelWarn, "SumUp API deprecation", attrs...)
}

type deprecationWarnings struct {
	handler func(context.Context, Deprecation)
	last    sync.Map
}

var deprecationLink = regexp.MustCompile(`<([^<>\s]+)>\s*;\s*rel="(successor-version|deprecation)"`)

func (w *deprecationWarnings) report(ctx context.Context, id string, headers http.Header) {
	if w.handler == nil || id == "" {
		return
	}
	d := Deprecation{OperationID: id}
	if value, ok := strings.CutPrefix(headers.Get("Deprecation"), "@"); ok {
		if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
			date := time.Unix(seconds, 0).UTC()
			if date.Year() >= 1 && date.Year() <= 9999 {
				d.DeprecatedAt = date
			}
		}
	}
	if value := headers.Get("Sunset"); value != "" {
		if date, err := http.ParseTime(value); err == nil {
			d.SunsetAt = date
		}
	}
	if d.DeprecatedAt.IsZero() && d.SunsetAt.IsZero() {
		return
	}
	for _, link := range headers.Values("Link") {
		for _, match := range deprecationLink.FindAllStringSubmatch(link, -1) {
			switch match[2] {
			case "successor-version":
				d.SuccessorVersion = match[1]
			case "deprecation":
				d.Documentation = match[1]
			}
		}
	}
	if previous, _ := w.last.Swap(id, d); previous == d {
		return
	}
	// A diagnostic must never interrupt a successful payment or mask an API error.
	defer func() { _ = recover() }()
	w.handler(ctx, d)
}
