package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	_ "modernc.org/sqlite"
)

type Store struct {
	db         *sql.DB
	tx         *sql.Tx
	protection core.ProtectionProvider
}

type execQuerier interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Open(ctx context.Context, path string, protection core.ProtectionProvider) (*Store, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	store := &Store{db: db, protection: protection}
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) WithTx(ctx context.Context, fn func(core.Repository) error) error {
	if s.tx != nil {
		return fn(s)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	child := &Store{db: s.db, tx: tx, protection: s.protection}
	if err := fn(child); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) SaveContact(ctx context.Context, contact core.Contact) error {
	if contact.CreatedAt.IsZero() {
		contact.CreatedAt = time.Now().UTC()
	}
	if err := contact.Validate(); err != nil {
		return err
	}
	nameKey, err := s.contactNameKey(contact.Name, contact.Access)
	if err != nil {
		return err
	}
	name := contact.Name
	summary := contact.Summary
	if contactHasPrivateContent(contact) {
		if s.protection == nil {
			return core.ErrProtectionProviderRequired
		}
		protectedName, err := protectPlain(ctx, s.protection, contact.Name)
		if err != nil {
			return err
		}
		name = protectedName
		protectedSummary, err := protectPlain(ctx, s.protection, contact.Summary)
		if err != nil {
			return err
		}
		summary = protectedSummary
	}
	return s.withConn(func(conn execQuerier) error {
		_, err := conn.ExecContext(ctx, `
INSERT INTO contacts (id, kind, name, name_key, summary, access, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, name = excluded.name, name_key = excluded.name_key, summary = excluded.summary, access = excluded.access`,
			contact.ID, contact.Kind, name, nameKey, summary, contact.Access, contact.CreatedAt.Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) FindContactByName(ctx context.Context, name string, access core.AccessScope) (core.Contact, error) {
	name = core.NormalizeName(name)
	if access == "" {
		access = core.AccessProfessional
	}
	nameKey, err := s.contactNameKey(name, access)
	if err != nil {
		return core.Contact{}, err
	}
	var c core.Contact
	var created string
	err = s.queryRow(ctx, `SELECT id, kind, name, summary, access, created_at FROM contacts WHERE (name_key = ? OR lower(name) = lower(?)) AND access = ?`, nameKey, name, access).
		Scan(&c.ID, &c.Kind, &c.Name, &c.Summary, &c.Access, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Contact{}, core.ErrNotFound
	}
	if err != nil {
		return core.Contact{}, err
	}
	c.CreatedAt = parseTime(created)
	return s.revealContact(ctx, c)
}

func (s *Store) GetContact(ctx context.Context, id core.ID) (core.Contact, error) {
	var c core.Contact
	var created string
	err := s.queryRow(ctx, `SELECT id, kind, name, summary, access, created_at FROM contacts WHERE id = ?`, id).
		Scan(&c.ID, &c.Kind, &c.Name, &c.Summary, &c.Access, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Contact{}, core.ErrNotFound
	}
	if err != nil {
		return core.Contact{}, err
	}
	c.CreatedAt = parseTime(created)
	return s.redactOrRevealContact(ctx, c)
}

func (s *Store) ListContacts(ctx context.Context, filter core.ContactFilter) ([]core.Contact, error) {
	query := `SELECT id, kind, name, summary, access, created_at FROM contacts ORDER BY lower(name)`
	needle := strings.ToLower(filter.Query)
	rows, err := s.query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var contacts []core.Contact
	for rows.Next() {
		var c core.Contact
		var created string
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &c.Summary, &c.Access, &created); err != nil {
			return nil, err
		}
		c.CreatedAt = parseTime(created)
		if !filter.Policy.Allows(c.Access, false) {
			continue
		}
		c, err = s.redactOrRevealContact(ctx, c)
		if err != nil {
			return nil, err
		}
		if needle != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Summary+" "+string(c.Kind)), needle) {
			continue
		}
		contacts = append(contacts, c)
	}
	return contacts, rows.Err()
}

func (s *Store) SaveNote(ctx context.Context, note core.Note) error {
	if note.ID == "" {
		note.ID = core.NewID("note")
	}
	if note.Access == "" {
		note.Access = core.AccessProfessional
	}
	if note.CreatedAt.IsZero() {
		note.CreatedAt = time.Now().UTC()
	}
	title := note.Title
	body := note.Body
	provenance := note.Provenance
	if noteHasPrivateContent(note) {
		if s.protection == nil {
			return core.ErrProtectionProviderRequired
		}
		protectedTitle, err := s.protection.Protect(ctx, note.Title)
		if err != nil {
			return err
		}
		title = protectedTitle
		protected, err := s.protection.Protect(ctx, note.Body)
		if err != nil {
			return err
		}
		body = protected
		provenance, err = protectProvenance(ctx, s.protection, provenance)
		if err != nil {
			return err
		}
	}
	return s.withConn(func(conn execQuerier) error {
		_, err := conn.ExecContext(ctx, `
INSERT INTO notes (id, contact_id, title, body, private, access, source_type, source_path, source_anchor, source_excerpt, imported_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET title = excluded.title, body = excluded.body, private = excluded.private, access = excluded.access`,
			note.ID, note.ContactID, title, body, boolInt(note.Private), note.Access,
			provenance.SourceType, provenance.SourcePath, provenance.SourceAnchor, provenance.SourceExcerpt,
			provenance.ImportedAt.Format(time.RFC3339Nano), note.CreatedAt.Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) ListNotes(ctx context.Context, contactID core.ID, policy core.Policy) ([]core.Note, error) {
	rows, err := s.query(ctx, `SELECT id, contact_id, title, body, private, access, source_type, source_path, source_anchor, source_excerpt, imported_at, created_at FROM notes WHERE contact_id = ? ORDER BY created_at`, contactID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notes []core.Note
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		if !policy.Allows(note.Access, note.Private) {
			continue
		}
		if noteHasPrivateContent(note) {
			if s.protection == nil {
				return nil, core.ErrProtectionProviderRequired
			}
			title, err := s.protection.Reveal(ctx, note.Title)
			if err != nil {
				return nil, err
			}
			note.Title = title
			body, err := s.protection.Reveal(ctx, note.Body)
			if err != nil {
				return nil, err
			}
			note.Body = body
			provenance, err := revealProvenance(ctx, s.protection, note.Provenance)
			if err != nil {
				return nil, err
			}
			note.Provenance = provenance
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}

func (s *Store) SaveRelationship(ctx context.Context, relationship core.Relationship) error {
	if relationship.ID == "" {
		relationship.ID = core.NewID("rel")
	}
	if relationship.Access == "" {
		relationship.Access = core.AccessProfessional
	}
	if relationship.CreatedAt.IsZero() {
		relationship.CreatedAt = time.Now().UTC()
	}
	summary := relationship.Summary
	provenance := relationship.Provenance
	if relationship.Access == core.AccessPrivate && (summary != "" || provenanceHasContent(provenance)) {
		if s.protection == nil {
			return core.ErrProtectionProviderRequired
		}
		if summary != "" {
			protected, err := protectPlain(ctx, s.protection, summary)
			if err != nil {
				return err
			}
			summary = protected
		}
		var err error
		provenance, err = protectProvenance(ctx, s.protection, provenance)
		if err != nil {
			return err
		}
	}
	return s.withConn(func(conn execQuerier) error {
		_, err := conn.ExecContext(ctx, `
INSERT INTO relationships (id, from_contact_id, to_contact_id, kind, summary, access, source_type, source_path, source_anchor, source_excerpt, imported_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, summary = excluded.summary, access = excluded.access`,
			relationship.ID, relationship.FromContactID, relationship.ToContactID, relationship.Kind, summary, relationship.Access,
			provenance.SourceType, provenance.SourcePath, provenance.SourceAnchor, provenance.SourceExcerpt,
			provenance.ImportedAt.Format(time.RFC3339Nano), relationship.CreatedAt.Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) ListRelationships(ctx context.Context, contactID core.ID, policy core.Policy) ([]core.Relationship, error) {
	rows, err := s.query(ctx, `SELECT relationships.id, relationships.from_contact_id, relationships.to_contact_id, relationships.kind, relationships.summary, relationships.access, relationships.source_type, relationships.source_path, relationships.source_anchor, relationships.source_excerpt, relationships.imported_at, relationships.created_at, from_contact.access, to_contact.access
FROM relationships
JOIN contacts AS from_contact ON from_contact.id = relationships.from_contact_id
JOIN contacts AS to_contact ON to_contact.id = relationships.to_contact_id
WHERE relationships.from_contact_id = ? OR relationships.to_contact_id = ?
ORDER BY relationships.created_at`, contactID, contactID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var relationships []core.Relationship
	for rows.Next() {
		var r core.Relationship
		var imported, created string
		var fromAccess, toAccess core.AccessScope
		if err := rows.Scan(&r.ID, &r.FromContactID, &r.ToContactID, &r.Kind, &r.Summary, &r.Access,
			&r.Provenance.SourceType, &r.Provenance.SourcePath, &r.Provenance.SourceAnchor, &r.Provenance.SourceExcerpt, &imported, &created, &fromAccess, &toAccess); err != nil {
			return nil, err
		}
		r.Provenance.ImportedAt = parseTime(imported)
		r.CreatedAt = parseTime(created)
		if policy.Allows(r.Access, false) {
			if !policy.Allows(fromAccess, false) || !policy.Allows(toAccess, false) {
				continue
			}
			if r.Access == core.AccessPrivate && r.Summary != "" {
				if s.protection == nil {
					return nil, core.ErrProtectionProviderRequired
				}
				summary, err := revealProtected(ctx, s.protection, r.Summary)
				if err != nil {
					return nil, err
				}
				r.Summary = summary
			}
			if r.Access == core.AccessPrivate && provenanceHasContent(r.Provenance) {
				if s.protection == nil {
					return nil, core.ErrProtectionProviderRequired
				}
				provenance, err := revealProvenance(ctx, s.protection, r.Provenance)
				if err != nil {
					return nil, err
				}
				r.Provenance = provenance
			}
			relationships = append(relationships, r)
		}
	}
	return relationships, rows.Err()
}

func (s *Store) SaveDate(ctx context.Context, date core.ImportantDate) error {
	if date.ID == "" {
		date.ID = core.NewID("date")
	}
	if date.Access == "" {
		date.Access = core.AccessProfessional
	}
	if date.CreatedAt.IsZero() {
		date.CreatedAt = time.Now().UTC()
	}
	contextNoteTitle := date.ContextNoteTitle
	provenance := date.Provenance
	if dateHasPrivateContent(date) && (contextNoteTitle != "" || provenanceHasContent(provenance)) {
		if s.protection == nil {
			return core.ErrProtectionProviderRequired
		}
		if contextNoteTitle != "" {
			protected, err := protectPlain(ctx, s.protection, contextNoteTitle)
			if err != nil {
				return err
			}
			contextNoteTitle = protected
		}
		var err error
		provenance, err = protectProvenance(ctx, s.protection, provenance)
		if err != nil {
			return err
		}
	}
	return s.withConn(func(conn execQuerier) error {
		_, err := conn.ExecContext(ctx, `
INSERT INTO important_dates (id, contact_id, kind, label, date_value, recurs_annually, access, private_context, context_note_title, source_type, source_path, source_anchor, source_excerpt, imported_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, label = excluded.label, date_value = excluded.date_value, recurs_annually = excluded.recurs_annually, access = excluded.access`,
			date.ID, date.ContactID, date.Kind, date.Label, core.DateOnly(date.Date), boolInt(date.RecursAnnually), date.Access,
			boolInt(date.PrivateContext), contextNoteTitle,
			provenance.SourceType, provenance.SourcePath, provenance.SourceAnchor, provenance.SourceExcerpt,
			provenance.ImportedAt.Format(time.RFC3339Nano), date.CreatedAt.Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) ListDates(ctx context.Context, filter core.DateFilter) ([]core.ImportantDate, error) {
	query := `SELECT id, contact_id, kind, label, date_value, recurs_annually, access, private_context, context_note_title, source_type, source_path, source_anchor, source_excerpt, imported_at, created_at FROM important_dates`
	var args []any
	if !filter.From.IsZero() && !filter.To.IsZero() {
		query += ` WHERE recurs_annually = 1 OR (date_value >= ? AND date_value <= ?)`
		args = append(args, core.DateOnly(filter.From), core.DateOnly(filter.To))
	}
	query += ` ORDER BY date_value`
	rows, err := s.query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dates []core.ImportantDate
	for rows.Next() {
		var d core.ImportantDate
		var dateValue, imported, created string
		var recurs, privateContext int
		if err := rows.Scan(&d.ID, &d.ContactID, &d.Kind, &d.Label, &dateValue, &recurs, &d.Access, &privateContext, &d.ContextNoteTitle,
			&d.Provenance.SourceType, &d.Provenance.SourcePath, &d.Provenance.SourceAnchor, &d.Provenance.SourceExcerpt, &imported, &created); err != nil {
			return nil, err
		}
		when, err := core.ParseDateOnly(dateValue)
		if err != nil {
			return nil, err
		}
		d.Date = when
		d.RecursAnnually = recurs == 1
		d.PrivateContext = privateContext == 1
		d.Provenance.ImportedAt = parseTime(imported)
		d.CreatedAt = parseTime(created)
		if !filter.Policy.Allows(d.Access, d.PrivateContext) {
			continue
		}
		if dateHasPrivateContent(d) && (d.ContextNoteTitle != "" || provenanceHasContent(d.Provenance)) {
			if s.protection == nil {
				return nil, core.ErrProtectionProviderRequired
			}
			contextNoteTitle, err := revealProtected(ctx, s.protection, d.ContextNoteTitle)
			if err != nil {
				return nil, err
			}
			provenance, err := revealProvenance(ctx, s.protection, d.Provenance)
			if err != nil {
				return nil, err
			}
			d.ContextNoteTitle = contextNoteTitle
			d.Provenance = provenance
		}
		dates = append(dates, d)
	}
	return dates, rows.Err()
}

func (s *Store) SaveDraft(ctx context.Context, draft core.ImportDraft) error {
	return saveDraft(ctx, s, draft, false)
}

func (s *Store) UpdateDraft(ctx context.Context, draft core.ImportDraft) error {
	return saveDraft(ctx, s, draft, true)
}

func (s *Store) ClaimDraftStatus(ctx context.Context, id core.ID, from core.DraftStatus, to core.DraftStatus, updatedAt time.Time) (bool, error) {
	var claimed bool
	err := s.withConn(func(conn execQuerier) error {
		result, err := conn.ExecContext(ctx, `UPDATE drafts SET status = ?, updated_at = ? WHERE id = ? AND status = ?`, to, updatedAt.Format(time.RFC3339Nano), id, from)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		claimed = affected == 1
		return nil
	})
	return claimed, err
}

func (s *Store) GetDraft(ctx context.Context, id core.ID) (core.ImportDraft, error) {
	var draft core.ImportDraft
	var candidates string
	var created, updated string
	var private int
	err := s.queryRow(ctx, `SELECT id, source_path, source_title, raw_markdown, private, status, candidates_json, candidate_count, created_at, updated_at FROM drafts WHERE id = ?`, id).
		Scan(&draft.ID, &draft.SourcePath, &draft.SourceTitle, &draft.RawMarkdown, &private, &draft.Status, &candidates, &draft.CandidateCount, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ImportDraft{}, core.ErrNotFound
	}
	if err != nil {
		return core.ImportDraft{}, err
	}
	draft.Private = private == 1
	if draft.Private {
		if s.protection == nil {
			return core.ImportDraft{}, core.ErrProtectionProviderRequired
		}
		sourcePath, err := revealProtected(ctx, s.protection, draft.SourcePath)
		if err != nil {
			return core.ImportDraft{}, err
		}
		sourceTitle, err := revealProtected(ctx, s.protection, draft.SourceTitle)
		if err != nil {
			return core.ImportDraft{}, err
		}
		raw, err := revealProtected(ctx, s.protection, draft.RawMarkdown)
		if err != nil {
			return core.ImportDraft{}, err
		}
		revealedCandidates, err := revealProtected(ctx, s.protection, candidates)
		if err != nil {
			return core.ImportDraft{}, err
		}
		draft.SourcePath = sourcePath
		draft.SourceTitle = sourceTitle
		draft.RawMarkdown = raw
		candidates = revealedCandidates
	}
	if err := json.Unmarshal([]byte(candidates), &draft.Candidates); err != nil {
		return core.ImportDraft{}, err
	}
	draft.CandidateCount = len(draft.Candidates)
	draft.CreatedAt = parseTime(created)
	draft.UpdatedAt = parseTime(updated)
	return draft, nil
}

func (s *Store) ListDrafts(ctx context.Context, filter core.DraftFilter) ([]core.ImportDraft, error) {
	query := `SELECT id, source_path, source_title, status, private, candidate_count, created_at, updated_at FROM drafts`
	var args []any
	if filter.Status != "" {
		query += ` WHERE status = ?`
		args = append(args, filter.Status)
	}
	query += ` ORDER BY updated_at DESC`
	rows, err := s.query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var drafts []core.ImportDraft
	for rows.Next() {
		var draft core.ImportDraft
		var created, updated string
		var private int
		if err := rows.Scan(&draft.ID, &draft.SourcePath, &draft.SourceTitle, &draft.Status, &private, &draft.CandidateCount, &created, &updated); err != nil {
			return nil, err
		}
		draft.Private = private == 1
		if draft.Private {
			if s.protection != nil {
				sourcePath, err := revealProtected(ctx, s.protection, draft.SourcePath)
				if err != nil {
					return nil, err
				}
				sourceTitle, err := revealProtected(ctx, s.protection, draft.SourceTitle)
				if err != nil {
					return nil, err
				}
				draft.SourcePath = sourcePath
				draft.SourceTitle = sourceTitle
			} else {
				draft.SourcePath = ""
				draft.SourceTitle = ""
			}
		}
		draft.Candidates = make([]core.DraftCandidate, draft.CandidateCount)
		draft.CreatedAt = parseTime(created)
		draft.UpdatedAt = parseTime(updated)
		drafts = append(drafts, draft)
	}
	return drafts, rows.Err()
}

func saveDraft(ctx context.Context, s *Store, draft core.ImportDraft, update bool) error {
	draft.Private = draft.Private || draftHasPrivateContent(draft)
	draft.CandidateCount = len(draft.Candidates)
	candidates, err := json.Marshal(draft.Candidates)
	if err != nil {
		return err
	}
	rawMarkdown := draft.RawMarkdown
	candidatePayload := string(candidates)
	sourcePath := draft.SourcePath
	sourceTitle := draft.SourceTitle
	if draft.Private {
		if s.protection == nil {
			return core.ErrProtectionProviderRequired
		}
		sourcePath, err = protectPlain(ctx, s.protection, sourcePath)
		if err != nil {
			return err
		}
		sourceTitle, err = protectPlain(ctx, s.protection, sourceTitle)
		if err != nil {
			return err
		}
		rawMarkdown, err = protectPlain(ctx, s.protection, rawMarkdown)
		if err != nil {
			return err
		}
		candidatePayload, err = protectPlain(ctx, s.protection, candidatePayload)
		if err != nil {
			return err
		}
	}
	if draft.UpdatedAt.IsZero() {
		draft.UpdatedAt = time.Now().UTC()
	}
	if draft.CreatedAt.IsZero() {
		draft.CreatedAt = draft.UpdatedAt
	}
	return s.withConn(func(conn execQuerier) error {
		if update {
			result, err := conn.ExecContext(ctx, `
UPDATE drafts SET source_path = ?, source_title = ?, raw_markdown = ?, private = ?, status = ?, candidates_json = ?, candidate_count = ?, updated_at = ?
WHERE id = ?`,
				sourcePath, sourceTitle, rawMarkdown, boolInt(draft.Private), draft.Status, candidatePayload, draft.CandidateCount, draft.UpdatedAt.Format(time.RFC3339Nano), draft.ID)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err == nil && affected == 0 {
				return core.ErrNotFound
			}
			return nil
		}
		_, err := conn.ExecContext(ctx, `
INSERT INTO drafts (id, source_path, source_title, raw_markdown, private, status, candidates_json, candidate_count, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET source_path = excluded.source_path, source_title = excluded.source_title, raw_markdown = excluded.raw_markdown, private = excluded.private, status = excluded.status, candidates_json = excluded.candidates_json, candidate_count = excluded.candidate_count, updated_at = excluded.updated_at`,
			draft.ID, sourcePath, sourceTitle, rawMarkdown, boolInt(draft.Private), draft.Status, candidatePayload, draft.CandidateCount, draft.CreatedAt.Format(time.RFC3339Nano), draft.UpdatedAt.Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) withConn(fn func(execQuerier) error) error {
	if s.tx != nil {
		return fn(s.tx)
	}
	return fn(s.db)
}

func (s *Store) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if s.tx != nil {
		return s.tx.QueryContext(ctx, query, args...)
	}
	return s.db.QueryContext(ctx, query, args...)
}

func (s *Store) queryRow(ctx context.Context, query string, args ...any) *sql.Row {
	if s.tx != nil {
		return s.tx.QueryRowContext(ctx, query, args...)
	}
	return s.db.QueryRowContext(ctx, query, args...)
}

func scanNote(rows *sql.Rows) (core.Note, error) {
	var n core.Note
	var imported, created string
	var private int
	if err := rows.Scan(&n.ID, &n.ContactID, &n.Title, &n.Body, &private, &n.Access,
		&n.Provenance.SourceType, &n.Provenance.SourcePath, &n.Provenance.SourceAnchor, &n.Provenance.SourceExcerpt,
		&imported, &created); err != nil {
		return core.Note{}, err
	}
	n.Private = private == 1
	n.Provenance.ImportedAt = parseTime(imported)
	n.CreatedAt = parseTime(created)
	return n, nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func parseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func IsNotFound(err error) bool {
	return errors.Is(err, core.ErrNotFound)
}

func draftHasPrivateContent(draft core.ImportDraft) bool {
	if draft.Private {
		return true
	}
	for _, candidate := range draft.Candidates {
		if candidate.Private || candidate.Access == core.AccessPrivate {
			return true
		}
	}
	return false
}

func noteHasPrivateContent(note core.Note) bool {
	return note.Private || note.Access == core.AccessPrivate
}

func dateHasPrivateContent(date core.ImportantDate) bool {
	return date.PrivateContext || date.Access == core.AccessPrivate
}

func contactHasPrivateContent(contact core.Contact) bool {
	return contact.Access == core.AccessPrivate
}

func provenanceHasContent(provenance core.Provenance) bool {
	return provenance.SourcePath != "" || provenance.SourceAnchor != "" || provenance.SourceExcerpt != ""
}

const redactedContactField = "[redacted]"

func (s *Store) redactOrRevealContact(ctx context.Context, contact core.Contact) (core.Contact, error) {
	if !contactHasPrivateContent(contact) {
		return contact, nil
	}
	if s.protection == nil {
		contact.Name = redactedContactField
		contact.Summary = redactedContactField
		return contact, nil
	}
	return s.revealContact(ctx, contact)
}

func (s *Store) revealContact(ctx context.Context, contact core.Contact) (core.Contact, error) {
	if !contactHasPrivateContent(contact) {
		return contact, nil
	}
	if s.protection == nil {
		return core.Contact{}, core.ErrProtectionProviderRequired
	}
	name, err := revealProtected(ctx, s.protection, contact.Name)
	if err != nil {
		return core.Contact{}, err
	}
	summary, err := revealProtected(ctx, s.protection, contact.Summary)
	if err != nil {
		return core.Contact{}, err
	}
	contact.Name = name
	contact.Summary = summary
	return contact, nil
}

const privateContactNameKeyPurpose = "meshycrm:contact-name-key:v1"

func (s *Store) contactNameKey(name string, access core.AccessScope) (string, error) {
	normalized := strings.ToLower(core.NormalizeName(name))
	if access == core.AccessPrivate {
		if s.protection == nil {
			return "", core.ErrProtectionProviderRequired
		}
		lookup, ok := s.protection.(core.LookupKeyProvider)
		if !ok {
			return "", core.ErrProtectionProviderRequired
		}
		key, err := lookup.LookupKey(privateContactNameKeyPurpose, normalized)
		if err != nil {
			return "", err
		}
		return "private:" + key, nil
	}
	return publicContactNameKey(normalized), nil
}

func (s *Store) LookupKey(purpose string, plaintext string) (string, error) {
	if s.protection == nil {
		return "", core.ErrProtectionProviderRequired
	}
	lookup, ok := s.protection.(core.LookupKeyProvider)
	if !ok {
		return "", core.ErrProtectionProviderRequired
	}
	return lookup.LookupKey(purpose, plaintext)
}

func publicContactNameKey(name string) string {
	normalized := strings.ToLower(core.NormalizeName(name))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

func protectProvenance(ctx context.Context, provider core.ProtectionProvider, provenance core.Provenance) (core.Provenance, error) {
	var err error
	provenance.SourcePath, err = protectPlain(ctx, provider, provenance.SourcePath)
	if err != nil {
		return core.Provenance{}, err
	}
	provenance.SourceAnchor, err = protectPlain(ctx, provider, provenance.SourceAnchor)
	if err != nil {
		return core.Provenance{}, err
	}
	provenance.SourceExcerpt, err = protectPlain(ctx, provider, provenance.SourceExcerpt)
	if err != nil {
		return core.Provenance{}, err
	}
	return provenance, nil
}

func revealProvenance(ctx context.Context, provider core.ProtectionProvider, provenance core.Provenance) (core.Provenance, error) {
	var err error
	provenance.SourcePath, err = revealProtected(ctx, provider, provenance.SourcePath)
	if err != nil {
		return core.Provenance{}, err
	}
	provenance.SourceAnchor, err = revealProtected(ctx, provider, provenance.SourceAnchor)
	if err != nil {
		return core.Provenance{}, err
	}
	provenance.SourceExcerpt, err = revealProtected(ctx, provider, provenance.SourceExcerpt)
	if err != nil {
		return core.Provenance{}, err
	}
	return provenance, nil
}

const (
	protectedPlainPrefix       = "meshycrm-protected:v1:"
	legacyProtectedPlainPrefix = "protected:"
)

func protectPlain(ctx context.Context, provider core.ProtectionProvider, value string) (string, error) {
	protected, err := provider.Protect(ctx, value)
	if err != nil {
		return "", err
	}
	return protectedPlainPrefix + protected, nil
}

func revealProtected(ctx context.Context, provider core.ProtectionProvider, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if strings.HasPrefix(value, protectedPlainPrefix) {
		return provider.Reveal(ctx, strings.TrimPrefix(value, protectedPlainPrefix))
	}
	if strings.HasPrefix(value, legacyProtectedPlainPrefix) {
		return provider.Reveal(ctx, strings.TrimPrefix(value, legacyProtectedPlainPrefix))
	}
	return value, nil
}
