package models

import (
	"time"
)

type User struct {
	ID          string
	Email       string
	Phone       string
	MFAType     string
	TOTPSecret  string
	MFAEnrolled bool
	CreatedAt   time.Time
}

type MagicLink struct {
	ID         string
	UserID     string
	TokenHash  string
	ExpiresAt  time.Time
	UsedAt     *time.Time
	IP         string
	UserAgent  string
	SendCount  int
	LastSentAt time.Time
}

type Passkey struct {
	ID         string
	UserID     string
	PublicKey  []byte
	SignCount  uint32
	CreatedAt  time.Time
	Credential []byte
	AAGUID     []byte
	LastUsedAt *time.Time
}

type AuditLog struct {
	ID        string
	Event     string
	UserID    string
	IP        string
	Location  string
	UserAgent string
	Metadata  map[string]string
	Timestamp time.Time
}

type PreAuthSession struct {
	ID        string
	UserID    string
	Methods   []string
	ExpiresAt time.Time
	WebAuthnSession []byte
}
