package ical

import (
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/query"
)

type Exporter struct {
	Now func() time.Time
}

type Calendar struct {
	Content string
	Events  int
}

func (e Exporter) Export(results []query.UpcomingResult, includePrivate bool) Calendar {
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now().UTC()
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//MeshyCRM//Local Relationship Projection//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	for _, result := range results {
		writeEvent(&b, result, now, includePrivate)
	}
	b.WriteString("END:VCALENDAR\r\n")
	return Calendar{Content: b.String(), Events: len(results)}
}

func writeEvent(b *strings.Builder, result query.UpcomingResult, now time.Time, includePrivate bool) {
	b.WriteString("BEGIN:VEVENT\r\n")
	b.WriteString("UID:")
	b.WriteString(escapeText("meshycrm-" + string(result.Date.ID) + "-" + result.OccursOn.Format("20060102") + "@local"))
	b.WriteString("\r\n")
	b.WriteString("DTSTAMP:")
	b.WriteString(now.Format("20060102T150405Z"))
	b.WriteString("\r\n")
	b.WriteString("DTSTART;VALUE=DATE:")
	b.WriteString(result.OccursOn.Format("20060102"))
	b.WriteString("\r\n")
	b.WriteString("SUMMARY:")
	b.WriteString(escapeText(summary(result)))
	b.WriteString("\r\n")
	description := result.Date.Label
	if includePrivate || !result.Date.PrivateContext {
		if result.Date.Provenance.SourceExcerpt != "" {
			description = strings.TrimSpace(description + " " + result.Date.Provenance.SourceExcerpt)
		}
	}
	b.WriteString("DESCRIPTION:")
	b.WriteString(escapeText(description))
	b.WriteString("\r\n")
	b.WriteString("END:VEVENT\r\n")
}

func summary(result query.UpcomingResult) string {
	label := result.Date.Label
	if label == "" {
		label = string(result.Date.Kind)
	}
	return result.Contact.Name + " " + label
}

func escapeText(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, ";", `\;`)
	value = strings.ReplaceAll(value, ",", `\,`)
	return value
}
