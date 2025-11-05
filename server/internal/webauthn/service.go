package webauthn

import (
    "bytes"
    "encoding/json"
    "time"

    "github.com/go-webauthn/webauthn/protocol"
    gowebauthn "github.com/go-webauthn/webauthn/webauthn"

    "github.com/hr-ai/ai-rec/auth/internal/models"
    "github.com/hr-ai/ai-rec/auth/internal/repository"
)

type Service struct {
    wa   *gowebauthn.WebAuthn
    repo repository.Store
}

type LoginResult struct {
    ID        []byte
    SignCount uint32
}

func NewService(wa *gowebauthn.WebAuthn, repo repository.Store) *Service {
    return &Service{wa: wa, repo: repo}
}

func (s *Service) BeginRegistration(user models.User) (protocol.PublicKeyCredentialCreationOptions, []byte, error) {
    webUser, err := s.buildUser(user)
    if err != nil {
        return protocol.PublicKeyCredentialCreationOptions{}, nil, err
    }
    creation, sessionData, err := s.wa.BeginRegistration(webUser)
    if err != nil {
        return protocol.PublicKeyCredentialCreationOptions{}, nil, err
    }
    encoded, err := json.Marshal(sessionData)
    if err != nil {
        return protocol.PublicKeyCredentialCreationOptions{}, nil, err
    }
    return creation.Response, encoded, nil
}

func (s *Service) FinishRegistration(user models.User, sessionBytes []byte, responseBytes []byte) (models.Passkey, error) {
    webUser, err := s.buildUser(user)
    if err != nil {
        return models.Passkey{}, err
    }
    var sessionData gowebauthn.SessionData
    if err := json.Unmarshal(sessionBytes, &sessionData); err != nil {
        return models.Passkey{}, err
    }
    credentialResponse, err := protocol.ParseCredentialCreationResponse(bytes.NewReader(responseBytes))
    if err != nil {
        return models.Passkey{}, err
    }
    credential, err := s.wa.FinishRegistration(webUser, sessionData, credentialResponse)
    if err != nil {
        return models.Passkey{}, err
    }
    passkey := models.Passkey{
        UserID:     user.ID,
        Credential: credential.ID,
        PublicKey:  credential.PublicKey,
        SignCount:  credential.Authenticator.SignCount,
        CreatedAt:  time.Now().UTC(),
        AAGUID:     credential.Authenticator.AAGUID[:],
    }
    return passkey, nil
}

func (s *Service) BeginLogin(user models.User) (protocol.PublicKeyCredentialRequestOptions, []byte, error) {
    webUser, err := s.buildUser(user)
    if err != nil {
        return protocol.PublicKeyCredentialRequestOptions{}, nil, err
    }
    assertion, sessionData, err := s.wa.BeginLogin(webUser)
    if err != nil {
        return protocol.PublicKeyCredentialRequestOptions{}, nil, err
    }
    encoded, err := json.Marshal(sessionData)
    if err != nil {
        return protocol.PublicKeyCredentialRequestOptions{}, nil, err
    }
    return assertion.Response, encoded, nil
}

func (s *Service) FinishLogin(user models.User, sessionBytes []byte, responseBytes []byte) (LoginResult, error) {
    webUser, err := s.buildUser(user)
    if err != nil {
        return LoginResult{}, err
    }
    var sessionData gowebauthn.SessionData
    if err := json.Unmarshal(sessionBytes, &sessionData); err != nil {
        return LoginResult{}, err
    }
    assertionResponse, err := protocol.ParseCredentialRequestResponse(bytes.NewReader(responseBytes))
    if err != nil {
        return LoginResult{}, err
    }
    credential, err := s.wa.FinishLogin(webUser, sessionData, assertionResponse)
    if err != nil {
        return LoginResult{}, err
    }
    return LoginResult{
        ID:        credential.ID,
        SignCount: credential.Authenticator.SignCount,
    }, nil
}

func (s *Service) buildUser(user models.User) (*user, error) {
    credentials, err := s.repo.ListPasskeys(user.ID)
    if err != nil {
        return nil, err
    }
    return &user{info: user, credentials: credentials}, nil
}

type user struct {
    info        models.User
    credentials []models.Passkey
}

func (u *user) WebAuthnID() []byte {
    return []byte(u.info.ID)
}

func (u *user) WebAuthnName() string {
    return u.info.Email
}

func (u *user) WebAuthnDisplayName() string {
    if u.info.Email != "" {
        return u.info.Email
    }
    return u.info.ID
}

func (u *user) WebAuthnIcon() string {
    return ""
}

func (u *user) WebAuthnCredentials() []gowebauthn.Credential {
    creds := make([]gowebauthn.Credential, 0, len(u.credentials))
    for _, pk := range u.credentials {
        authenticator := gowebauthn.Authenticator{
            SignCount: pk.SignCount,
        }
        if len(pk.AAGUID) == len(authenticator.AAGUID) {
            copy(authenticator.AAGUID[:], pk.AAGUID)
        }
        creds = append(creds, gowebauthn.Credential{
            ID:            pk.Credential,
            PublicKey:     pk.PublicKey,
            Authenticator: authenticator,
        })
    }
    return creds
}

func (u *user) AddCredential(cred gowebauthn.Credential) {
    // handled by Service.FinishRegistration
}
