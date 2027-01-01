package client

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var deprecationLink = regexp.MustCompile(`<([^<>\s]+)>\s*;\s*rel="(successor-version|deprecation)"`)

func (c *Client) logDeprecation(ctx context.Context, id string, headers http.Header) {
	if c.logger == nil || id == "" {
		return
	}
	// A logger failure must never interrupt a payment or mask an API error.
	defer func() { _ = recover() }()
	if !c.logger.Enabled(ctx, slog.LevelWarn) {
		return
	}

	var attrs []slog.Attr
	if value, ok := strings.CutPrefix(headers.Get("Deprecation"), "@"); ok {
		if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
			date := time.Unix(seconds, 0).UTC()
			if date.Year() >= 1 && date.Year() <= 9999 {
				attrs = append(attrs, slog.Time("deprecated_at", date))
			}
		}
	}
	if value := headers.Get("Sunset"); value != "" {
		if date, err := http.ParseTime(value); err == nil {
			attrs = append(attrs, slog.Time("sunset_at", date))
		}
	}
	if len(attrs) == 0 {
		return
	}
	attrs = append(attrs, slog.String("operation", id))
	for _, link := range headers.Values("Link") {
		for _, match := range deprecationLink.FindAllStringSubmatch(link, -1) {
			switch match[2] {
			case "successor-version":
				attrs = append(attrs, slog.String("successor_version", match[1]))
			case "deprecation":
				attrs = append(attrs, slog.String("documentation", match[1]))
			}
		}
	}
	c.logger.LogAttrs(ctx, slog.LevelWarn, "sumup.api.deprecation", attrs...)
}
