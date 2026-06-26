package core

import "time"

type RelationshipKind string

const (
	RelationshipTeammateHistory RelationshipKind = "teammate_history"
	RelationshipAuthorship      RelationshipKind = "authorship"
	RelationshipOwnership       RelationshipKind = "ownership"
	RelationshipReference       RelationshipKind = "reference"
	RelationshipCollaboration   RelationshipKind = "collaboration"
	RelationshipServiceOwner    RelationshipKind = "service_owner"
)

type Relationship struct {
	ID            ID
	FromContactID ID
	ToContactID   ID
	Kind          RelationshipKind
	Summary       string
	Access        AccessScope
	Provenance    Provenance
	CreatedAt     time.Time
}
