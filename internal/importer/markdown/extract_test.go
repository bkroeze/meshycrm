package markdown

import (
	"os"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
)

func TestTeammateDraftExtraction(t *testing.T) {
	content, err := os.ReadFile("../../../testdata/markdown/teammate.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := DraftFromMarkdown("teammate.md", content, time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	assertCandidate(t, draft, core.CandidateContact, "Ada Lovelace")
	assertCandidate(t, draft, core.CandidateContact, "Analytical Engines")
	assertRelationship(t, draft, core.RelationshipTeammateHistory)
	assertDate(t, draft, core.DateBirthday, "1815-12-10", true)
	assertDate(t, draft, core.DateFollowUp, "2026-07-01", false)
}

func TestServiceDraftExtraction(t *testing.T) {
	content, err := os.ReadFile("../../../testdata/markdown/service.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := DraftFromMarkdown("service.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	assertCandidate(t, draft, core.CandidateContact, "Miniswar")
	assertCandidate(t, draft, core.CandidateContact, "bkroeze")
	assertRelationship(t, draft, core.RelationshipAuthorship)
	assertRelationship(t, draft, core.RelationshipOwnership)
	assertDate(t, draft, core.DateRenewal, "2026-08-15", false)
}

func TestAmbiguousDateStaysUncertain(t *testing.T) {
	content, err := os.ReadFile("../../../testdata/markdown/ambiguous.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := DraftFromMarkdown("ambiguous.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range draft.Candidates {
		if candidate.Kind == core.CandidateDate && candidate.Uncertain {
			return
		}
	}
	t.Fatal("expected uncertain date candidate")
}

func TestInvalidISODateCandidateStaysUncertain(t *testing.T) {
	draft, err := DraftFromMarkdown("invalid.md", []byte("# Ada\nFollow-up: 2026-99-99\n"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range draft.Candidates {
		if candidate.Kind == core.CandidateDate && candidate.DateValue == "2026-99-99" {
			if !candidate.Uncertain {
				t.Fatal("invalid date candidate should be uncertain")
			}
			if candidate.UncertaintyReason == "" {
				t.Fatal("invalid date candidate should explain uncertainty")
			}
			return
		}
	}
	t.Fatal("missing invalid date candidate")
}

func assertCandidate(t *testing.T, draft core.ImportDraft, kind core.DraftCandidateKind, name string) {
	t.Helper()
	for _, candidate := range draft.Candidates {
		if candidate.Kind == kind && candidate.ContactName == name {
			return
		}
	}
	t.Fatalf("missing %s candidate %q in %#v", kind, name, draft.Candidates)
}

func assertRelationship(t *testing.T, draft core.ImportDraft, kind core.RelationshipKind) {
	t.Helper()
	for _, candidate := range draft.Candidates {
		if candidate.Kind == core.CandidateRelationship && candidate.RelationshipKind == kind {
			return
		}
	}
	t.Fatalf("missing relationship %s", kind)
}

func assertDate(t *testing.T, draft core.ImportDraft, kind core.DateKind, value string, recurs bool) {
	t.Helper()
	for _, candidate := range draft.Candidates {
		if candidate.Kind == core.CandidateDate && candidate.DateKind == kind && candidate.DateValue == value && candidate.RecursAnnually == recurs {
			return
		}
	}
	t.Fatalf("missing date %s %s", kind, value)
}
