package core

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"time"
)

type ID string

type ContactKind string

const (
	ContactPerson       ContactKind = "person"
	ContactOrganization ContactKind = "organization"
	ContactService      ContactKind = "service"
	ContactProject      ContactKind = "project"
	ContactVendor       ContactKind = "vendor"
	ContactTeam         ContactKind = "team"
)

type Contact struct {
	ID        ID
	Kind      ContactKind
	Name      string
	Summary   string
	Access    AccessScope
	CreatedAt time.Time
}

func NewID(prefix string) ID {
	var b [10]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ID(prefix + "_" + strings.ReplaceAll(time.Now().UTC().Format("20060102150405.000000000"), ".", ""))
	}
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b[:])
	return ID(prefix + "_" + strings.ToLower(enc))
}

func (c Contact) Validate() error {
	if strings.TrimSpace(string(c.ID)) == "" {
		return errors.Join(ErrInvalid, errors.New("contact id is required"))
	}
	if !c.Kind.Valid() {
		return errors.Join(ErrInvalid, errors.New("contact kind is invalid"))
	}
	if strings.TrimSpace(c.Name) == "" {
		return errors.Join(ErrInvalid, errors.New("contact name is required"))
	}
	if c.Access == "" {
		return errors.Join(ErrInvalid, errors.New("contact access is required"))
	}
	return nil
}

func (k ContactKind) Valid() bool {
	switch k {
	case ContactPerson, ContactOrganization, ContactService, ContactProject, ContactVendor, ContactTeam:
		return true
	default:
		return false
	}
}

func NormalizeName(name string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(name)), " ")
}

func DefaultContactKind(kind string) ContactKind {
	switch ContactKind(strings.ToLower(strings.TrimSpace(kind))) {
	case ContactOrganization:
		return ContactOrganization
	case ContactService:
		return ContactService
	case ContactProject:
		return ContactProject
	case ContactVendor:
		return ContactVendor
	case ContactTeam:
		return ContactTeam
	default:
		return ContactPerson
	}
}
