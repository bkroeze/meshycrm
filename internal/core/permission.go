package core

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

type AccessScope string

const (
	AccessPublic       AccessScope = "public"
	AccessProfessional AccessScope = "professional"
	AccessPrivate      AccessScope = "private"
)

var (
	ErrInvalid                    = errors.New("invalid")
	ErrNotFound                   = errors.New("not found")
	ErrPermissionDenied           = errors.New("permission denied")
	ErrProtectionProviderRequired = errors.New("protection provider required")
)

type Policy struct {
	Scopes map[AccessScope]bool
}

func NewPolicy(scopes ...AccessScope) Policy {
	p := Policy{Scopes: map[AccessScope]bool{}}
	for _, scope := range scopes {
		if scope != "" {
			p.Scopes[scope] = true
		}
	}
	return p
}

func DefaultPolicy() Policy {
	return NewPolicy(AccessPublic, AccessProfessional)
}

func MeshPolicy() Policy {
	return NewPolicy(AccessPublic, AccessProfessional)
}

func PrivatePolicy() Policy {
	return NewPolicy(AccessPublic, AccessProfessional, AccessPrivate)
}

func ParsePolicy(value string) (Policy, error) {
	if strings.TrimSpace(value) == "" {
		return DefaultPolicy(), nil
	}
	var scopes []AccessScope
	for _, raw := range strings.Split(value, ",") {
		scope := AccessScope(strings.ToLower(strings.TrimSpace(raw)))
		switch scope {
		case AccessPublic, AccessProfessional, AccessPrivate:
			scopes = append(scopes, scope)
		default:
			return Policy{}, fmt.Errorf("%w: unknown scope %q", ErrInvalid, raw)
		}
	}
	return NewPolicy(scopes...), nil
}

func (p Policy) Allows(access AccessScope, private bool) bool {
	if len(p.Scopes) == 0 {
		p = DefaultPolicy()
	}
	if private || access == AccessPrivate {
		return p.Scopes[AccessPrivate]
	}
	if access == "" {
		access = AccessProfessional
	}
	return p.Scopes[access] || (access == AccessPublic && p.Scopes[AccessProfessional])
}

type ProtectionProvider interface {
	Protect(ctx context.Context, plaintext string) (string, error)
	Reveal(ctx context.Context, protected string) (string, error)
}

type LookupKeyProvider interface {
	LookupKey(purpose string, plaintext string) (string, error)
}

type PassphraseProtection struct {
	key [32]byte
}

func NewPassphraseProtection(passphrase string) (*PassphraseProtection, error) {
	if strings.TrimSpace(passphrase) == "" {
		return nil, ErrProtectionProviderRequired
	}
	key := sha256.Sum256([]byte(passphrase))
	return &PassphraseProtection{key: key}, nil
}

func (p *PassphraseProtection) Protect(_ context.Context, plaintext string) (string, error) {
	block, err := aes.NewCipher(p.key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	payload := append(nonce, ciphertext...)
	return "v1:" + base64.RawStdEncoding.EncodeToString(payload), nil
}

func (p *PassphraseProtection) Reveal(_ context.Context, protected string) (string, error) {
	if !strings.HasPrefix(protected, "v1:") {
		return "", fmt.Errorf("%w: unknown protected payload version", ErrInvalid)
	}
	payload, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(protected, "v1:"))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(p.key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(payload) < gcm.NonceSize() {
		return "", fmt.Errorf("%w: protected payload is too short", ErrInvalid)
	}
	nonce := payload[:gcm.NonceSize()]
	ciphertext := payload[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func (p *PassphraseProtection) LookupKey(purpose string, plaintext string) (string, error) {
	if strings.TrimSpace(purpose) == "" {
		return "", fmt.Errorf("%w: lookup key purpose is required", ErrInvalid)
	}
	mac := hmac.New(sha256.New, p.key[:])
	_, _ = mac.Write([]byte(purpose))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(plaintext))
	return "v1:" + hex.EncodeToString(mac.Sum(nil)), nil
}
