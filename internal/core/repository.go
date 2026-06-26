package core

import (
	"context"
	"time"
)

type ContactFilter struct {
	Query  string
	Policy Policy
}

type DateFilter struct {
	From   time.Time
	To     time.Time
	Policy Policy
}

type DraftFilter struct {
	Status DraftStatus
}

type Repository interface {
	WithTx(ctx context.Context, fn func(Repository) error) error

	SaveContact(ctx context.Context, contact Contact) error
	FindContactByName(ctx context.Context, name string, access AccessScope) (Contact, error)
	GetContact(ctx context.Context, id ID) (Contact, error)
	ListContacts(ctx context.Context, filter ContactFilter) ([]Contact, error)

	SaveNote(ctx context.Context, note Note) error
	ListNotes(ctx context.Context, contactID ID, policy Policy) ([]Note, error)

	SaveRelationship(ctx context.Context, relationship Relationship) error
	ListRelationships(ctx context.Context, contactID ID, policy Policy) ([]Relationship, error)

	SaveDate(ctx context.Context, date ImportantDate) error
	ListDates(ctx context.Context, filter DateFilter) ([]ImportantDate, error)

	SaveDraft(ctx context.Context, draft ImportDraft) error
	GetDraft(ctx context.Context, id ID) (ImportDraft, error)
	ListDrafts(ctx context.Context, filter DraftFilter) ([]ImportDraft, error)
	ClaimDraftStatus(ctx context.Context, id ID, from DraftStatus, to DraftStatus, updatedAt time.Time) (bool, error)
	UpdateDraft(ctx context.Context, draft ImportDraft) error
}
