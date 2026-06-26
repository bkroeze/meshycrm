package ical

import (
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
)

func MapDate(contact core.Contact, date core.ImportantDate, occursOn time.Time) query.UpcomingResult {
	return query.UpcomingResult{Contact: contact, Date: date, OccursOn: occursOn}
}
