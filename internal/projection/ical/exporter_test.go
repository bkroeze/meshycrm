package ical

import (
	"strings"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
)

func TestExportProducesStableCalendarEvent(t *testing.T) {
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada Lovelace", Access: core.AccessProfessional}
	when, _ := core.ParseDateOnly("1815-12-10")
	result := query.UpcomingResult{
		Contact:  contact,
		OccursOn: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
		Date: core.ImportantDate{
			ID:             "date_birthday",
			ContactID:      contact.ID,
			Kind:           core.DateBirthday,
			Label:          "Birthday",
			Date:           when,
			RecursAnnually: true,
			Access:         core.AccessProfessional,
		},
	}
	calendar := Exporter{Now: func() time.Time { return time.Date(2026, 6, 25, 12, 0, 0, 0, time.UTC) }}.Export([]query.UpcomingResult{result}, false)
	for _, want := range []string{"BEGIN:VCALENDAR", "BEGIN:VEVENT", "UID:meshycrm-date_birthday-20261210@local", "DTSTART;VALUE=DATE:20261210", "SUMMARY:Ada Lovelace Birthday"} {
		if !strings.Contains(calendar.Content, want) {
			t.Fatalf("calendar missing %q:\n%s", want, calendar.Content)
		}
	}
}

func TestExportOmitsPrivateDescriptionContext(t *testing.T) {
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional}
	when, _ := core.ParseDateOnly("2026-07-01")
	result := query.UpcomingResult{
		Contact:  contact,
		OccursOn: when,
		Date: core.ImportantDate{
			ID:             "date_private",
			ContactID:      contact.ID,
			Kind:           core.DateFollowUp,
			Label:          "Follow-up",
			Date:           when,
			Access:         core.AccessPrivate,
			PrivateContext: true,
			Provenance:     core.Provenance{SourceExcerpt: "secret context"},
		},
	}
	calendar := Exporter{Now: func() time.Time { return time.Date(2026, 6, 25, 12, 0, 0, 0, time.UTC) }}.Export([]query.UpcomingResult{result}, false)
	if strings.Contains(calendar.Content, "secret context") {
		t.Fatalf("private context leaked:\n%s", calendar.Content)
	}
}
