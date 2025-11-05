package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hr-ai/ai-rec/auth/internal/models"
)

// PostgresRepository persists auth entities in PostgreSQL.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) UpsertUser(user models.User) (models.User, error) {
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	if user.ID == "" {
		user.ID = uuid.NewString()
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now().UTC()
	}

	_, err := r.db.Exec(`
		INSERT INTO users (id, email, email_normalized, phone, mfa_type, totp_secret, mfa_enrolled, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (email_normalized) DO UPDATE
		SET phone = EXCLUDED.phone,
		    mfa_type = EXCLUDED.mfa_type,
		    totp_secret = EXCLUDED.totp_secret,
		    mfa_enrolled = EXCLUDED.mfa_enrolled
	`, user.ID, user.Email, user.Email, user.Phone, user.MFAType, user.TOTPSecret, user.MFAEnrolled, user.CreatedAt)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *PostgresRepository) GetUserByEmail(email string) (models.User, error) {
	return r.getUser("email_normalized", strings.ToLower(strings.TrimSpace(email)))
}

func (r *PostgresRepository) GetUserByID(id string) (models.User, error) {
	return r.getUser("id", id)
}

func (r *PostgresRepository) getUser(column string, value any) (models.User, error) {
	row := r.db.QueryRow(`
		SELECT id, email, phone, mfa_type, totp_secret, mfa_enrolled, created_at
		FROM users
		WHERE `+column+` = $1
	`, value)
	var user models.User
	err := row.Scan(&user.ID, &user.Email, &user.Phone, &user.MFAType, &user.TOTPSecret, &user.MFAEnrolled, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (r *PostgresRepository) SaveMagicLink(link models.MagicLink) (models.MagicLink, error) {
	if link.ID == "" {
		link.ID = uuid.NewString()
	}
	if link.LastSentAt.IsZero() {
		link.LastSentAt = time.Now().UTC()
	}
	_, err := r.db.Exec(`
		INSERT INTO magic_links (id, user_id, token_hash, expires_at, used_at, ip, user_agent, send_count, last_sent_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		ON CONFLICT (id) DO UPDATE
		SET expires_at = EXCLUDED.expires_at,
		    used_at = EXCLUDED.used_at,
		    ip = EXCLUDED.ip,
		    user_agent = EXCLUDED.user_agent,
		    send_count = EXCLUDED.send_count,
		    last_sent_at = EXCLUDED.last_sent_at
	`, link.ID, link.UserID, link.TokenHash, link.ExpiresAt, link.UsedAt, link.IP, link.UserAgent, link.SendCount, link.LastSentAt)
	if err != nil {
		return models.MagicLink{}, err
	}
	return link, nil
}

func (r *PostgresRepository) UpdateMagicLink(link models.MagicLink) error {
	_, err := r.db.Exec(`
		UPDATE magic_links
		SET used_at = $1,
		    ip = $2,
		    user_agent = $3
		WHERE id = $4
	`, link.UsedAt, link.IP, link.UserAgent, link.ID)
	return err
}

func (r *PostgresRepository) ListUserMagicLinks(userID string) ([]models.MagicLink, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, token_hash, expires_at, used_at, ip, user_agent, send_count, last_sent_at
		FROM magic_links
		WHERE user_id = $1
		ORDER BY last_sent_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []models.MagicLink
	for rows.Next() {
		var link models.MagicLink
		err := rows.Scan(&link.ID, &link.UserID, &link.TokenHash, &link.ExpiresAt, &link.UsedAt, &link.IP, &link.UserAgent, &link.SendCount, &link.LastSentAt)
		if err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

func (r *PostgresRepository) GetMagicLinkByHash(hash string) (models.MagicLink, error) {
	row := r.db.QueryRow(`
		SELECT id, user_id, token_hash, expires_at, used_at, ip, user_agent, send_count, last_sent_at
		FROM magic_links
		WHERE token_hash = $1
	`, hash)
	var link models.MagicLink
	err := row.Scan(&link.ID, &link.UserID, &link.TokenHash, &link.ExpiresAt, &link.UsedAt, &link.IP, &link.UserAgent, &link.SendCount, &link.LastSentAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.MagicLink{}, ErrNotFound
	}
	if err != nil {
		return models.MagicLink{}, err
	}
	return link, nil
}

func (r *PostgresRepository) SavePreAuth(session models.PreAuthSession) (models.PreAuthSession, error) {
	if session.ID == "" {
		session.ID = uuid.NewString()
	}
	data, err := json.Marshal(session.Methods)
	if err != nil {
		return models.PreAuthSession{}, err
	}
	_, err = r.db.Exec(`
		INSERT INTO pre_auth_sessions (id, user_id, methods, expires_at, webauthn_session, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (id) DO UPDATE
		SET methods = EXCLUDED.methods,
		    expires_at = EXCLUDED.expires_at,
		    webauthn_session = EXCLUDED.webauthn_session
	`, session.ID, session.UserID, data, session.ExpiresAt, session.WebAuthnSession)
	if err != nil {
		return models.PreAuthSession{}, err
	}
	return session, nil
}

func (r *PostgresRepository) GetPreAuth(id string) (models.PreAuthSession, error) {
	row := r.db.QueryRow(`
		SELECT id, user_id, methods, expires_at, webauthn_session
		FROM pre_auth_sessions
		WHERE id = $1
	`, id)
	var session models.PreAuthSession
	var methodsJSON []byte
	var webauthnSession []byte
	err := row.Scan(&session.ID, &session.UserID, &methodsJSON, &session.ExpiresAt, &webauthnSession)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PreAuthSession{}, ErrNotFound
	}
	if err != nil {
		return models.PreAuthSession{}, err
	}
	if err := json.Unmarshal(methodsJSON, &session.Methods); err != nil {
		return models.PreAuthSession{}, err
	}
	session.WebAuthnSession = webauthnSession
	if time.Now().After(session.ExpiresAt) {
		// Clean up expired session.
		_, _ = r.db.Exec(`DELETE FROM pre_auth_sessions WHERE id = $1`, id)
		return models.PreAuthSession{}, ErrNotFound
	}
	return session, nil
}

func (r *PostgresRepository) SavePasskey(pk models.Passkey) (models.Passkey, error) {
	if pk.ID == "" {
		pk.ID = uuid.NewString()
	}
	if pk.CreatedAt.IsZero() {
		pk.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.Exec(`
		INSERT INTO passkeys (id, user_id, public_key, credential, sign_count, created_at, aaguid, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE
		SET public_key = EXCLUDED.public_key,
		    credential = EXCLUDED.credential,
		    sign_count = EXCLUDED.sign_count,
		    aaguid = EXCLUDED.aaguid,
		    last_used_at = COALESCE(EXCLUDED.last_used_at, passkeys.last_used_at)
	`, pk.ID, pk.UserID, pk.PublicKey, pk.Credential, pk.SignCount, pk.CreatedAt, pk.AAGUID, pk.LastUsedAt)
	if err != nil {
		return models.Passkey{}, err
	}
	return pk, nil
}

func (r *PostgresRepository) ListPasskeys(userID string) ([]models.Passkey, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, public_key, credential, sign_count, created_at, aaguid, last_used_at
		FROM passkeys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var passkeys []models.Passkey
	for rows.Next() {
		var pk models.Passkey
		var lastUsed sql.NullTime
		err := rows.Scan(&pk.ID, &pk.UserID, &pk.PublicKey, &pk.Credential, &pk.SignCount, &pk.CreatedAt, &pk.AAGUID, &lastUsed)
		if err != nil {
			return nil, err
		}
		if lastUsed.Valid {
			pk.LastUsedAt = &lastUsed.Time
		}
		passkeys = append(passkeys, pk)
	}
	return passkeys, rows.Err()
}

func (r *PostgresRepository) UpdatePreAuthWebAuthnSession(id string, data []byte) error {
	_, err := r.db.Exec(`
		UPDATE pre_auth_sessions
		SET webauthn_session = $2
		WHERE id = $1
	`, id, data)
	return err
}

func (r *PostgresRepository) UpdatePasskeySignCount(credentialID []byte, signCount uint32) error {
	result, err := r.db.Exec(`
		UPDATE passkeys
		SET sign_count = $1,
		    last_used_at = NOW()
		WHERE credential = $2
	`, signCount, credentialID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) AddAudit(log models.AuditLog) error {
	if log.ID == "" {
		log.ID = uuid.NewString()
	}
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now().UTC()
	}
	var metadata any
	if log.Metadata != nil {
		data, err := json.Marshal(log.Metadata)
		if err != nil {
			return err
		}
		metadata = data
	}
	_, err := r.db.Exec(`
		INSERT INTO audit_logs (id, event, user_id, ip, location, user_agent, metadata, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, log.ID, log.Event, nullableUUID(log.UserID), log.IP, log.Location, log.UserAgent, metadata, log.Timestamp)
	return err
}

func (r *PostgresRepository) ListAudit(limit int) ([]models.AuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query(`
		SELECT id, event, user_id, ip, location, user_agent, metadata, timestamp
		FROM audit_logs
		ORDER BY timestamp DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		var metadata []byte
		var userID sql.NullString
		err := rows.Scan(&log.ID, &log.Event, &userID, &log.IP, &log.Location, &log.UserAgent, &metadata, &log.Timestamp)
		if err != nil {
			return nil, err
		}
		if userID.Valid {
			log.UserID = userID.String
		}
		if len(metadata) > 0 {
			if err := json.Unmarshal(metadata, &log.Metadata); err != nil {
				return nil, err
			}
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

func nullableUUID(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}
