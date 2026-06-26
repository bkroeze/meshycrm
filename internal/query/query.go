package query

import (
	"context"
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
)

type Service struct {
	Repo core.Repository
}

type ContactResult struct {
	Contact       core.Contact
	Notes         []core.Note
	Relationships []core.Relationship
	Dates         []core.ImportantDate
}

type UpcomingResult struct {
	Date     core.ImportantDate
	Contact  core.Contact
	OccursOn time.Time
}

func New(repo core.Repository) Service {
	return Service{Repo: repo}
}

func (s Service) ListContacts(ctx context.Context, term string, policy core.Policy) ([]core.Contact, error) {
	return s.Repo.ListContacts(ctx, core.ContactFilter{Query: term, Policy: policy})
}

func (s Service) GetContact(ctx context.Context, id core.ID, policy core.Policy) (ContactResult, error) {
	contact, err := s.Repo.GetContact(ctx, id)
	if err != nil {
		return ContactResult{}, err
	}
	if !policy.Allows(contact.Access, false) {
		return ContactResult{}, core.ErrPermissionDenied
	}
	notes, err := s.Repo.ListNotes(ctx, contact.ID, policy)
	if err != nil {
		return ContactResult{}, err
	}
	relationships, err := s.Repo.ListRelationships(ctx, contact.ID, policy)
	if err != nil {
		return ContactResult{}, err
	}
	allDates, err := s.Repo.ListDates(ctx, core.DateFilter{Policy: policy})
	if err != nil {
		return ContactResult{}, err
	}
	var dates []core.ImportantDate
	for _, date := range allDates {
		if date.ContactID == contact.ID {
			dates = append(dates, date)
		}
	}
	return ContactResult{Contact: contact, Notes: notes, Relationships: relationships, Dates: dates}, nil
}

func (s Service) SearchContacts(ctx context.Context, term string, policy core.Policy) ([]ContactResult, error) {
	contacts, err := s.Repo.ListContacts(ctx, core.ContactFilter{Policy: policy})
	if err != nil {
		return nil, err
	}
	allDates, err := s.Repo.ListDates(ctx, core.DateFilter{Policy: policy})
	if err != nil {
		return nil, err
	}
	results := make([]ContactResult, 0, len(contacts))
	for _, contact := range contacts {
		notes, err := s.Repo.ListNotes(ctx, contact.ID, policy)
		if err != nil {
			return nil, err
		}
		relationships, err := s.Repo.ListRelationships(ctx, contact.ID, policy)
		if err != nil {
			return nil, err
		}
		resultDates := make([]core.ImportantDate, 0)
		for _, date := range allDates {
			if date.ContactID == contact.ID {
				resultDates = append(resultDates, date)
			}
		}
		if term != "" && !resultMatches(term, contact, notes, relationships, resultDates) {
			continue
		}
		results = append(results, ContactResult{
			Contact:       contact,
			Notes:         notes,
			Relationships: relationships,
			Dates:         resultDates,
		})
	}
	return results, nil
}

func (s Service) Upcoming(ctx context.Context, from, to time.Time, policy core.Policy) ([]UpcomingResult, error) {
	dates, err := s.Repo.ListDates(ctx, core.DateFilter{From: from, To: to, Policy: policy})
	if err != nil {
		return nil, err
	}
	contacts := map[core.ID]core.Contact{}
	var results []UpcomingResult
	for _, date := range dates {
		occurrences := occurrencesInRange(date, from, to)
		if len(occurrences) == 0 {
			continue
		}
		contact, ok := contacts[date.ContactID]
		if !ok {
			var err error
			contact, err = s.Repo.GetContact(ctx, date.ContactID)
			if err != nil {
				return nil, err
			}
			contacts[date.ContactID] = contact
		}
		if !policy.Allows(contact.Access, false) {
			continue
		}
		for _, occurs := range occurrences {
			results = append(results, UpcomingResult{Date: date, Contact: contact, OccursOn: occurs})
		}
	}
	return results, nil
}

func resultMatches(term string, contact core.Contact, notes []core.Note, relationships []core.Relationship, dates []core.ImportantDate) bool {
	var haystack strings.Builder
	haystack.WriteString(contact.Name)
	haystack.WriteByte(' ')
	haystack.WriteString(contact.Summary)
	haystack.WriteByte(' ')
	haystack.WriteString(string(contact.Kind))
	for _, note := range notes {
		haystack.WriteByte(' ')
		haystack.WriteString(note.Title)
		haystack.WriteByte(' ')
		haystack.WriteString(note.Body)
	}
	for _, relationship := range relationships {
		haystack.WriteByte(' ')
		haystack.WriteString(string(relationship.Kind))
		haystack.WriteByte(' ')
		haystack.WriteString(relationship.Summary)
	}
	for _, date := range dates {
		haystack.WriteByte(' ')
		haystack.WriteString(string(date.Kind))
		haystack.WriteByte(' ')
		haystack.WriteString(date.Label)
	}
	return ContainsFold(haystack.String(), term)
}

func occurrencesInRange(date core.ImportantDate, from, to time.Time) []time.Time {
	if to.Before(from) {
		return nil
	}
	base := date.Date
	if date.RecursAnnually {
		var occurrences []time.Time
		for year := from.Year(); year <= to.Year(); year++ {
			candidate := time.Date(year, base.Month(), base.Day(), 0, 0, 0, 0, time.UTC)
			if !candidate.Before(startOfDay(from)) && !candidate.After(startOfDay(to)) {
				occurrences = append(occurrences, candidate)
			}
		}
		return occurrences
	}
	base = startOfDay(base)
	if base.Before(startOfDay(from)) || base.After(startOfDay(to)) {
		return nil
	}
	return []time.Time{base}
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
