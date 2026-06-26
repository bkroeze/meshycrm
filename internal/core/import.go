package core

import "time"

type DraftStatus string

const (
	DraftPending  DraftStatus = "pending"
	DraftAccepted DraftStatus = "accepted"
	DraftRejected DraftStatus = "rejected"
)

type DraftCandidateKind string

const (
	CandidateContact      DraftCandidateKind = "contact"
	CandidateNote         DraftCandidateKind = "note"
	CandidateRelationship DraftCandidateKind = "relationship"
	CandidateDate         DraftCandidateKind = "date"
)

type DraftCandidate struct {
	ID                ID
	Kind              DraftCandidateKind
	ContactKind       ContactKind
	ContactName       string
	RelatedKind       ContactKind
	RelatedName       string
	RelationshipKind  RelationshipKind
	DateKind          DateKind
	DateValue         string
	DateLabel         string
	RecursAnnually    bool
	Title             string
	Body              string
	Private           bool
	Access            AccessScope
	SourceExcerpt     string
	Uncertain         bool
	UncertaintyReason string
	AcceptedContactID ID
	AcceptedRelatedID ID
	AcceptedRecordID  ID
}

type ImportDraft struct {
	ID             ID
	SourcePath     string
	SourceTitle    string
	RawMarkdown    string
	Private        bool
	CandidateCount int
	Status         DraftStatus
	Candidates     []DraftCandidate
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (d ImportDraft) PendingCandidates() []DraftCandidate {
	out := make([]DraftCandidate, 0, len(d.Candidates))
	for _, candidate := range d.Candidates {
		if !candidate.Uncertain {
			out = append(out, candidate)
		}
	}
	return out
}

func (s DraftStatus) Valid() bool {
	switch s {
	case "", DraftPending, DraftAccepted, DraftRejected:
		return true
	default:
		return false
	}
}

func (d ImportDraft) CountCandidates() int {
	if len(d.Candidates) > 0 {
		return len(d.Candidates)
	}
	return d.CandidateCount
}
