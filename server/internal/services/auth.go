package services

import (
    "errors"
    "fmt"
    "strings"
    "sync"
    "time"

    "github.com/google/uuid"

    "github.com/hr-ai/ai-rec/auth/internal/config"
    "github.com/hr-ai/ai-rec/auth/internal/email"
	"github.com/hr-ai/ai-rec/auth/internal/mfa"
	"github.com/hr-ai/ai-rec/auth/internal/models"
	"github.com/hr-ai/ai-rec/auth/internal/repository"
	"github.com/hr-ai/ai-rec/auth/internal/sms"
	"github.com/hr-ai/ai-rec/auth/internal/tokens"
    "github.com/hr-ai/ai-rec/auth/internal/util"
    "github.com/hr-ai/ai-rec/auth/internal/webauthn"
    "github.com/go-webauthn/webauthn/protocol"
)

var (
	ErrRateLimited  = errors.New("too many requests")
	ErrInvalidMFA   = errors.New("invalid mfa verification")
	ErrExpired      = errors.New("token expired or already used")
	ErrMissingEmail = errors.New("email required")
	ErrMissingPhone = errors.New("phone number required for sms channel")
)

type AuthService struct {
	repo       repository.Store
	cfg        config.Config
	email      email.Sender
	sms        sms.Sender
	webauthn   *webauthn.Service
	lock       sync.Mutex
	attempts   map[string][]time.Time
	preAuthTTL time.Duration
}

func NewAuthService(repo repository.Store, cfg config.Config, sender email.Sender, smsSender sms.Sender, web *webauthn.Service) *AuthService {
	return &AuthService{
		repo:       repo,
		cfg:        cfg,
		email:      sender,
		sms:        smsSender,
		webauthn:   web,
		attempts:   make(map[string][]time.Time),
		preAuthTTL: 10 * time.Minute,
	}
}

func (s *AuthService) SendMagicLink(emailAddr, phone, channel, ip, ua string) error {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))
	phone = strings.TrimSpace(phone)
	if emailAddr == "" {
		return ErrMissingEmail
	}
	channel = strings.ToLower(strings.TrimSpace(channel))
	if channel == "" {
		channel = "email"
	}
	s.lock.Lock()
	defer s.lock.Unlock()

	now := time.Now()
	if s.isRateLimited(ip, now) {
		return ErrRateLimited
	}
	s.recordAttempt(ip, now)

	user, err := s.repo.GetUserByEmail(emailAddr)
	if err != nil {
		if err != repository.ErrNotFound {
			return err
		}
		user = models.User{
			Email:     emailAddr,
			MFAType:   "",
			CreatedAt: now,
		}
		user, err = s.repo.UpsertUser(user)
		if err != nil {
			return err
		}
	}

	if phone != "" && user.Phone != phone {
		user.Phone = phone
		if _, err := s.repo.UpsertUser(user); err != nil {
			return err
		}
	}

	tooMany, err := s.tooManyRecentMagicLinks(user.ID, now)
	if err != nil {
		return err
	}
	if tooMany {
		return ErrRateLimited
	}

	token := uuid.NewString()
	hash := util.HashToken(token)
	link := models.MagicLink{
		UserID:     user.ID,
		TokenHash:  hash,
		ExpiresAt:  now.Add(s.cfg.MagicLinkTTL),
		IP:         ip,
		UserAgent:  ua,
		SendCount:  1,
		LastSentAt: now,
	}
	if _, err := s.repo.SaveMagicLink(link); err != nil {
		return err
	}

	magicURL := fmt.Sprintf("%s/callback?token=%s", strings.TrimRight(s.cfg.BaseURL, "/"), token)
	subject, body := email.BuildMagicLinkEmail(s.cfg.AppName, magicURL, ua, ip)
	switch channel {
	case "sms":
		if phone == "" {
			return ErrMissingPhone
		}
		smsBody := fmt.Sprintf("%s login link: %s (expires in 10 minutes)", s.cfg.AppName, magicURL)
		if err := s.sms.SendMagicLink(phone, smsBody); err != nil {
			return err
		}
	default:
		if err := s.email.SendMagicLink(emailAddr, subject, body); err != nil {
			return err
		}
	}

	metadata := map[string]string{
		"channel": channel,
	}
	if phone != "" {
		metadata["phone"] = phone
	}
	_ = s.repo.AddAudit(models.AuditLog{
		Event:     "magic_link_sent",
		UserID:    user.ID,
		IP:        ip,
		UserAgent: ua,
		Metadata:  metadata,
		Timestamp: time.Now(),
	})
	return nil
}

func (s *AuthService) VerifyMagicLink(rawToken, ip, ua string) (models.PreAuthSession, error) {
	hash := util.HashToken(rawToken)
	link, err := s.repo.GetMagicLinkByHash(hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return models.PreAuthSession{}, ErrExpired
		}
		return models.PreAuthSession{}, err
	}
	if link.UsedAt != nil || time.Now().After(link.ExpiresAt) {
		return models.PreAuthSession{}, ErrExpired
	}
	now := time.Now()
	link.UsedAt = &now
	link.IP = ip
	link.UserAgent = ua
	if err := s.repo.UpdateMagicLink(link); err != nil {
		return models.PreAuthSession{}, err
	}

	user, err := s.repo.GetUserByID(link.UserID)
	if err != nil {
		return models.PreAuthSession{}, err
	}

	methods := []string{"passkey", "totp"}
	if !user.MFAEnrolled {
		methods = []string{"passkey", "totp"}
	} else if user.MFAType == "passkey" {
		methods = []string{"passkey"}
	} else {
		methods = []string{"totp"}
	}

	session := models.PreAuthSession{
		UserID:    user.ID,
		Methods:   methods,
		ExpiresAt: time.Now().Add(s.preAuthTTL),
	}
	session, err = s.repo.SavePreAuth(session)
	if err != nil {
		return models.PreAuthSession{}, err
	}

	_ = s.repo.AddAudit(models.AuditLog{
		Event:     "magic_link_verified",
		UserID:    user.ID,
		IP:        ip,
		UserAgent: ua,
		Timestamp: now,
	})

	return session, nil
}

func (s *AuthService) EnrollTOTP(preAuthID string) (secret, uri string, err error) {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return "", "", err
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return "", "", err
	}
	secret, uri, err = mfa.GenerateTOTP(user.Email, s.cfg.AppName)
	if err != nil {
		return "", "", err
	}
	user.TOTPSecret = secret
	if _, err := s.repo.UpsertUser(user); err != nil {
		return "", "", err
	}
	return secret, uri, nil
}

func (s *AuthService) VerifyTOTP(preAuthID, code string) (string, string, error) {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return "", "", ErrInvalidMFA
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return "", "", err
	}
	if user.TOTPSecret == "" {
		return "", "", ErrInvalidMFA
	}
	if !mfa.ValidateTOTP(user.TOTPSecret, code) {
		return "", "", ErrInvalidMFA
	}

	user.MFAType = "totp"
	user.MFAEnrolled = true
	if _, err := s.repo.UpsertUser(user); err != nil {
		return "", "", err
	}
	return tokens.GenerateTokens(user, s.cfg)
}

func (s *AuthService) StartPasskeyRegistration(preAuthID string) (protocol.PublicKeyCredentialCreationOptions, error) {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}
	options, sessionBytes, err := s.webauthn.BeginRegistration(user)
	if err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}
	if err := s.repo.UpdatePreAuthWebAuthnSession(session.ID, sessionBytes); err != nil {
		return protocol.PublicKeyCredentialCreationOptions{}, err
	}
	return options, nil
}

func (s *AuthService) CompletePasskeyRegistration(preAuthID string, responseData []byte) error {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return err
	}
	if len(session.WebAuthnSession) == 0 {
		return errors.New("webauthn session missing")
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return err
	}
	passkey, err := s.webauthn.FinishRegistration(user, session.WebAuthnSession, responseData)
	if err != nil {
		return err
	}
	if _, err := s.repo.SavePasskey(passkey); err != nil {
		return err
	}
	if err := s.repo.UpdatePreAuthWebAuthnSession(session.ID, nil); err != nil {
		return err
	}
	user.MFAType = "passkey"
	user.MFAEnrolled = true
	if _, err := s.repo.UpsertUser(user); err != nil {
		return err
	}
	return nil
}

func (s *AuthService) StartPasskeyAuthentication(preAuthID string) (protocol.PublicKeyCredentialRequestOptions, error) {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}
	options, sessionBytes, err := s.webauthn.BeginLogin(user)
	if err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}
	if err := s.repo.UpdatePreAuthWebAuthnSession(session.ID, sessionBytes); err != nil {
		return protocol.PublicKeyCredentialRequestOptions{}, err
	}
	return options, nil
}

func (s *AuthService) CompletePasskeyAuthentication(preAuthID string, responseData []byte) (string, string, error) {
	session, err := s.repo.GetPreAuth(preAuthID)
	if err != nil {
		return "", "", ErrInvalidMFA
	}
	if len(session.WebAuthnSession) == 0 {
		return "", "", errors.New("webauthn session missing")
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return "", "", err
	}
	result, err := s.webauthn.FinishLogin(user, session.WebAuthnSession, responseData)
	if err != nil {
		return "", "", err
	}
	if err := s.repo.UpdatePasskeySignCount(result.ID, result.SignCount); err != nil {
		return "", "", err
	}
	if err := s.repo.UpdatePreAuthWebAuthnSession(session.ID, nil); err != nil {
		return "", "", err
	}
	user.MFAType = "passkey"
	user.MFAEnrolled = true
	if _, err := s.repo.UpsertUser(user); err != nil {
		return "", "", err
	}
	return tokens.GenerateTokens(user, s.cfg)
}

func (s *AuthService) isRateLimited(ip string, now time.Time) bool {
	window := now.Add(-time.Hour)
	attempts := s.attempts[ip]
	var recent []time.Time
	for _, t := range attempts {
		if t.After(window) {
			recent = append(recent, t)
		}
	}
	s.attempts[ip] = recent
	return len(recent) >= s.cfg.LoginAttemptsPerHour
}

func (s *AuthService) recordAttempt(ip string, now time.Time) {
	s.attempts[ip] = append(s.attempts[ip], now)
}

func (s *AuthService) tooManyRecentMagicLinks(userID string, now time.Time) (bool, error) {
	links, err := s.repo.ListUserMagicLinks(userID)
	if err != nil {
		return false, err
	}
	count := 0
	var lastSent time.Time
	for _, link := range links {
		if now.Sub(link.LastSentAt) <= time.Hour {
			count++
			if link.LastSentAt.After(lastSent) {
				lastSent = link.LastSentAt
			}
		}
	}
	if !lastSent.IsZero() && now.Sub(lastSent) < s.cfg.MagicLinkResendDelay {
		return true, nil
	}
	return count >= s.cfg.MagicLinkSendLimit, nil
}

func (s *AuthService) ListAudit(limit int) ([]models.AuditLog, error) {
	return s.repo.ListAudit(limit)
}

func (s *AuthService) IssueTokensForUser(userID string) (string, string, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return "", "", err
	}
	return tokens.GenerateTokens(user, s.cfg)
}
