package app

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
)

type App struct {
	Repo core.Repository
	Now  func() time.Time
}

type DraftEdits struct {
	FirstContactName string
}

type Acceptance struct {
	Draft            core.ImportDraft
	Noop             bool
	SkippedUncertain int
	Contacts         []core.Contact
	Notes            []core.Note
	Relations        []core.Relationship
	Dates            []core.ImportantDate
}

func New(repo core.Repository) *App {
	return &App{
		Repo: repo,
		Now:  func() time.Time { return time.Now().UTC() },
	}
}

func (a *App) SaveDraft(ctx context.Context, draft core.ImportDraft) (core.ImportDraft, error) {
	if draft.ID == "" {
		draft.ID = core.NewID("draft")
	}
	now := a.now()
	if draft.CreatedAt.IsZero() {
		draft.CreatedAt = now
	}
	draft.UpdatedAt = now
	if draft.Status == "" {
		draft.Status = core.DraftPending
	}
	normalizeDraftCandidatePrivacy(&draft)
	for i := range draft.Candidates {
		if draft.Candidates[i].ID == "" {
			draft.Candidates[i].ID = core.NewID("cand")
		}
	}
	return draft, a.Repo.SaveDraft(ctx, draft)
}

func (a *App) AcceptDraft(ctx context.Context, id core.ID, edits DraftEdits) (Acceptance, error) {
	var accepted Acceptance
	err := a.Repo.WithTx(ctx, func(repo core.Repository) error {
		draft, err := repo.GetDraft(ctx, id)
		if err != nil {
			return err
		}
		if draft.Status == core.DraftAccepted {
			accepted = Acceptance{Draft: draft, Noop: true}
			return nil
		}
		if draft.Status == core.DraftRejected {
			return fmt.Errorf("%w: rejected draft cannot be accepted", core.ErrInvalid)
		}
		normalizeDraftCandidatePrivacy(&draft)
		if edits.FirstContactName != "" {
			replaceFirstContactName(&draft, edits.FirstContactName)
		}
		now := a.now()
		claimed, err := repo.ClaimDraftStatus(ctx, draft.ID, core.DraftPending, core.DraftAccepted, now)
		if err != nil {
			return err
		}
		if !claimed {
			latest, err := repo.GetDraft(ctx, id)
			if err != nil {
				return err
			}
			if latest.Status == core.DraftAccepted {
				accepted = Acceptance{Draft: latest, Noop: true}
				return nil
			}
			return fmt.Errorf("%w: draft is not pending", core.ErrInvalid)
		}
		draft.Status = core.DraftAccepted
		draft.UpdatedAt = now
		accepted.Draft = draft
		for _, candidate := range draft.Candidates {
			if candidate.Uncertain {
				accepted.SkippedUncertain++
				continue
			}
			switch candidate.Kind {
			case core.CandidateContact:
				contact, err := ensureContact(ctx, repo, candidate.ContactName, candidate.ContactKind, candidate.Access, a.now())
				if err != nil {
					return err
				}
				accepted.Contacts = appendUniqueContact(accepted.Contacts, contact)
			case core.CandidateNote:
				contact, err := ensureContact(ctx, repo, candidate.ContactName, candidate.ContactKind, candidate.Access, a.now())
				if err != nil {
					return err
				}
				recordID, err := acceptedRecordID(repo, "note", draft, candidate, contact.ID)
				if err != nil {
					return err
				}
				note := core.Note{
					ID:        recordID,
					ContactID: contact.ID,
					Title:     candidate.Title,
					Body:      candidate.Body,
					Private:   candidate.Private,
					Access:    candidate.Access,
					Provenance: core.Provenance{
						SourceType:    "markdown",
						SourcePath:    draft.SourcePath,
						SourceAnchor:  draft.SourceTitle,
						SourceExcerpt: candidate.SourceExcerpt,
						ImportedAt:    a.now(),
					},
					CreatedAt: a.now(),
				}
				if err := repo.SaveNote(ctx, note); err != nil {
					return err
				}
				accepted.Notes = append(accepted.Notes, note)
			case core.CandidateRelationship:
				from, err := ensureContact(ctx, repo, candidate.ContactName, candidate.ContactKind, candidate.Access, a.now())
				if err != nil {
					return err
				}
				to, err := ensureContact(ctx, repo, candidate.RelatedName, candidate.RelatedKind, candidate.Access, a.now())
				if err != nil {
					return err
				}
				recordID, err := acceptedRecordID(repo, "rel", draft, candidate, from.ID, to.ID)
				if err != nil {
					return err
				}
				relationship := core.Relationship{
					ID:            recordID,
					FromContactID: from.ID,
					ToContactID:   to.ID,
					Kind:          candidate.RelationshipKind,
					Summary:       candidate.SourceExcerpt,
					Access:        candidate.Access,
					Provenance: core.Provenance{
						SourceType:    "markdown",
						SourcePath:    draft.SourcePath,
						SourceAnchor:  draft.SourceTitle,
						SourceExcerpt: candidate.SourceExcerpt,
						ImportedAt:    a.now(),
					},
					CreatedAt: a.now(),
				}
				if err := repo.SaveRelationship(ctx, relationship); err != nil {
					return err
				}
				accepted.Contacts = appendUniqueContact(accepted.Contacts, from)
				accepted.Contacts = appendUniqueContact(accepted.Contacts, to)
				accepted.Relations = append(accepted.Relations, relationship)
			case core.CandidateDate:
				contact, err := ensureContact(ctx, repo, candidate.ContactName, candidate.ContactKind, candidate.Access, a.now())
				if err != nil {
					return err
				}
				when, err := core.ParseDateOnly(candidate.DateValue)
				if err != nil {
					return err
				}
				recordID, err := acceptedRecordID(repo, "date", draft, candidate, contact.ID)
				if err != nil {
					return err
				}
				date := core.ImportantDate{
					ID:               recordID,
					ContactID:        contact.ID,
					Kind:             candidate.DateKind,
					Label:            candidate.DateLabel,
					Date:             when,
					RecursAnnually:   candidate.RecursAnnually,
					Access:           candidate.Access,
					PrivateContext:   candidate.Private || candidate.Access == core.AccessPrivate,
					ContextNoteTitle: draft.SourceTitle,
					Provenance: core.Provenance{
						SourceType:    "markdown",
						SourcePath:    draft.SourcePath,
						SourceAnchor:  draft.SourceTitle,
						SourceExcerpt: candidate.SourceExcerpt,
						ImportedAt:    a.now(),
					},
					CreatedAt: a.now(),
				}
				if err := repo.SaveDate(ctx, date); err != nil {
					return err
				}
				accepted.Contacts = appendUniqueContact(accepted.Contacts, contact)
				accepted.Dates = append(accepted.Dates, date)
			}
		}
		if err := repo.UpdateDraft(ctx, draft); err != nil {
			return err
		}
		accepted.Draft = draft
		return nil
	})
	return accepted, err
}

func (a *App) RejectDraft(ctx context.Context, id core.ID) (core.ImportDraft, bool, error) {
	draft, err := a.Repo.GetDraft(ctx, id)
	if err != nil {
		return core.ImportDraft{}, false, err
	}
	if draft.Status == core.DraftRejected {
		return draft, true, nil
	}
	if draft.Status == core.DraftAccepted {
		return core.ImportDraft{}, false, fmt.Errorf("%w: accepted draft cannot be rejected", core.ErrInvalid)
	}
	draft.Status = core.DraftRejected
	draft.UpdatedAt = a.now()
	return draft, false, a.Repo.UpdateDraft(ctx, draft)
}

func (a *App) ListDrafts(ctx context.Context, status core.DraftStatus) ([]core.ImportDraft, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("%w: unknown draft status %q", core.ErrInvalid, status)
	}
	return a.Repo.ListDrafts(ctx, core.DraftFilter{Status: status})
}

func (a *App) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now().UTC()
}

func ensureContact(ctx context.Context, repo core.Repository, name string, kind core.ContactKind, access core.AccessScope, now time.Time) (core.Contact, error) {
	name = core.NormalizeName(name)
	if name == "" {
		return core.Contact{}, fmt.Errorf("%w: contact name is required", core.ErrInvalid)
	}
	if access == "" {
		access = core.AccessProfessional
	}
	if existing, err := repo.FindContactByName(ctx, name, access); err == nil {
		return existing, nil
	} else if !errors.Is(err, core.ErrNotFound) {
		return core.Contact{}, err
	}
	if kind == "" {
		kind = core.ContactPerson
	}
	contact := core.Contact{
		ID:        core.NewID("contact"),
		Kind:      kind,
		Name:      name,
		Access:    access,
		CreatedAt: now,
	}
	if err := contact.Validate(); err != nil {
		return core.Contact{}, err
	}
	if err := repo.SaveContact(ctx, contact); err != nil {
		return core.Contact{}, err
	}
	return contact, nil
}

func normalizeDraftCandidatePrivacy(draft *core.ImportDraft) {
	for i := range draft.Candidates {
		if draft.Private || draft.Candidates[i].Private || draft.Candidates[i].Access == core.AccessPrivate {
			draft.Candidates[i].Private = true
			draft.Candidates[i].Access = core.AccessPrivate
			continue
		}
		if draft.Candidates[i].Access == "" {
			draft.Candidates[i].Access = core.AccessProfessional
		}
	}
}

func replaceFirstContactName(draft *core.ImportDraft, name string) {
	var old string
	for i := range draft.Candidates {
		if draft.Candidates[i].Kind == core.CandidateContact {
			old = draft.Candidates[i].ContactName
			draft.Candidates[i].ContactName = name
			break
		}
	}
	if old == "" {
		return
	}
	for i := range draft.Candidates {
		if draft.Candidates[i].ContactName == old {
			draft.Candidates[i].ContactName = name
		}
	}
}

func appendUniqueContact(contacts []core.Contact, contact core.Contact) []core.Contact {
	for _, existing := range contacts {
		if existing.ID == contact.ID {
			return contacts
		}
	}
	return append(contacts, contact)
}

const privateAcceptedRecordIDPurpose = "meshycrm:accepted-record-id:v1"

func acceptedRecordID(repo core.Repository, prefix string, draft core.ImportDraft, candidate core.DraftCandidate, stableParts ...core.ID) (core.ID, error) {
	parts := []string{
		prefix,
		draft.SourcePath,
		draft.SourceTitle,
		string(candidate.Kind),
		string(candidate.ContactKind),
		core.NormalizeName(candidate.ContactName),
		string(candidate.RelatedKind),
		core.NormalizeName(candidate.RelatedName),
		string(candidate.RelationshipKind),
		string(candidate.DateKind),
		candidate.DateValue,
		candidate.DateLabel,
		candidate.Title,
		candidate.Body,
		fmt.Sprint(candidate.RecursAnnually),
		string(candidate.Access),
	}
	for _, part := range stableParts {
		parts = append(parts, string(part))
	}
	material := strings.Join(parts, "\x00")
	if draft.Private || candidate.Private || candidate.Access == core.AccessPrivate {
		lookup, ok := repo.(core.LookupKeyProvider)
		if !ok {
			return "", core.ErrProtectionProviderRequired
		}
		key, err := lookup.LookupKey(privateAcceptedRecordIDPurpose+":"+prefix, material)
		if err != nil {
			return "", err
		}
		encodedKey := strings.TrimPrefix(key, "v1:")
		if decoded, err := hex.DecodeString(encodedKey); err == nil {
			material = string(decoded)
		} else {
			material = key
		}
	}
	sum := sha256.Sum256([]byte(material))
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:10])
	return core.ID(prefix + "_" + strings.ToLower(encoded)), nil
}
