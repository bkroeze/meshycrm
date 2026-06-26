package core

import (
	"fmt"
	"time"
)

type DateKind string

const (
	DateBirthday    DateKind = "birthday"
	DateFollowUp    DateKind = "follow_up"
	DateRenewal     DateKind = "renewal"
	DateAnniversary DateKind = "anniversary"
)

type ImportantDate struct {
	ID               ID
	ContactID        ID
	Kind             DateKind
	Label            string
	Date             time.Time
	RecursAnnually   bool
	Access           AccessScope
	Provenance       Provenance
	CreatedAt        time.Time
	PrivateContext   bool
	ContextNoteTitle string
}

func ParseDateOnly(value string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: date must use YYYY-MM-DD", ErrInvalid)
	}
	return t, nil
}

func DateOnly(t time.Time) string {
	return t.Format("2006-01-02")
}
