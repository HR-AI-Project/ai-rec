package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	gowebauthn "github.com/go-webauthn/webauthn/webauthn"
	_ "github.com/lib/pq"

	appconfig "github.com/hr-ai/ai-rec/auth/internal/config"
	"github.com/hr-ai/ai-rec/auth/internal/email"
	apphttp "github.com/hr-ai/ai-rec/auth/internal/http"
	"github.com/hr-ai/ai-rec/auth/internal/repository"
	"github.com/hr-ai/ai-rec/auth/internal/services"
	"github.com/hr-ai/ai-rec/auth/internal/sms"
	"github.com/hr-ai/ai-rec/auth/internal/webauthn"
	appmigrations "github.com/hr-ai/ai-rec/auth/migrations"
)

func main() {
	cfg := appconfig.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}

	if err := appmigrations.Apply(ctx, db); err != nil {
		log.Fatalf("database migrations failed: %v", err)
	}

	repo := repository.NewPostgresRepository(db)
	var emailSender email.Sender = email.LogSender{}
	if cfg.SendGridAPIKey != "" && cfg.SendGridFromEmail != "" {
		if sg, err := email.NewSendGridSender(cfg.SendGridAPIKey, cfg.SendGridFromEmail, cfg.SendGridFromName); err != nil {
			log.Printf("sendgrid setup failed, falling back to log sender: %v", err)
		} else {
			emailSender = sg
			log.Printf("sendgrid email sender initialised for %s", cfg.SendGridFromEmail)
		}
	}

	var smsSender sms.Sender = sms.LogSender{}
	if cfg.TwilioAccountSID != "" && cfg.TwilioAuthToken != "" && cfg.TwilioFromNumber != "" {
		if tw, err := sms.NewTwilioSender(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioFromNumber); err != nil {
			log.Printf("twilio setup failed, falling back to log sender: %v", err)
		} else {
			smsSender = tw
			log.Printf("twilio sms sender initialised from %s", cfg.TwilioFromNumber)
		}
	}

	waConfig := &gowebauthn.Config{
		RPDisplayName: cfg.AppName,
		RPID:          cfg.WebAuthnRPID,
		RPOrigins:     []string{cfg.WebAuthnOrigin},
		Timeouts: gowebauthn.TimeoutsConfig{
			Registration: gowebauthn.TimeoutConfig{Timeout: 90 * time.Second},
			Login:        gowebauthn.TimeoutConfig{Timeout: 60 * time.Second},
		},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementPreferred,
			UserVerification:   protocol.VerificationPreferred,
			RequireResidentKey: protocol.ResidentKeyNotRequired(),
		},
		AttestationPreference: protocol.PreferNoAttestation,
	}
	wa, err := gowebauthn.New(waConfig)
	if err != nil {
		log.Fatalf("webauthn init failed: %v", err)
	}

	webAuthn := webauthn.NewService(wa, repo)
	authService := services.NewAuthService(repo, cfg, emailSender, smsSender, webAuthn)

	server := apphttp.NewServer(cfg, authService)

	log.Printf("starting auth service on port %s", cfg.Port)
	if err := server.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
