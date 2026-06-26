package core

import "time"

type Provenance struct {
	SourceType    string
	SourcePath    string
	SourceAnchor  string
	SourceExcerpt string
	ImportedAt    time.Time
}

type Note struct {
	ID         ID
	ContactID  ID
	Title      string
	Body       string
	Private    bool
	Access     AccessScope
	Provenance Provenance
	CreatedAt  time.Time
}

func (n Note) Redacted() Note {
	if !n.Private {
		return n
	}
	n.Body = ""
	return n
}
