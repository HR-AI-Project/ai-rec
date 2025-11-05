package repository

import (
	"errors"

	"github.com/hr-ai/ai-rec/auth/internal/models"
)

var (
	ErrNotFound = errors.New("not found")
)

// Store describes the persistence contract required by the auth service.
type Store interface {
	UpsertUser(user models.User) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
	GetUserByID(id string) (models.User, error)

	SaveMagicLink(link models.MagicLink) (models.MagicLink, error)
	UpdateMagicLink(link models.MagicLink) error
	ListUserMagicLinks(userID string) ([]models.MagicLink, error)
	GetMagicLinkByHash(hash string) (models.MagicLink, error)

	SavePreAuth(session models.PreAuthSession) (models.PreAuthSession, error)
	GetPreAuth(id string) (models.PreAuthSession, error)
	UpdatePreAuthWebAuthnSession(id string, data []byte) error

	SavePasskey(pk models.Passkey) (models.Passkey, error)
	ListPasskeys(userID string) ([]models.Passkey, error)
	UpdatePasskeySignCount(credentialID []byte, signCount uint32) error

	AddAudit(log models.AuditLog) error
	ListAudit(limit int) ([]models.AuditLog, error)
}
