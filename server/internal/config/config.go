package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// Config captures runtime settings for the auth service.
type Config struct {
	AppName              string
	Port                 string
	BaseURL              string
	JWTSecret            string
	DatabaseURL          string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	MagicLinkTTL         time.Duration
	MagicLinkResendDelay time.Duration
	MagicLinkSendLimit   int
	LoginAttemptsPerHour int
	LoginCooldown        time.Duration
	LockoutDuration      time.Duration
	EmailSender          string
	SendGridAPIKey       string
	SendGridFromEmail    string
	SendGridFromName     string
	TwilioAccountSID     string
	TwilioAuthToken      string
	TwilioFromNumber     string
	WebAuthnRPID         string
	WebAuthnOrigin       string
}

// Load loads configuration values from environment variables or defaults.
func Load() Config {
	cfg := Config{
		AppName:              getEnv("AUTH_APP_NAME", "HR REC AI Auth"),
		Port:                 getEnv("AUTH_PORT", "8080"),
		BaseURL:              getEnv("AUTH_BASE_URL", "http://localhost:8080"),
		JWTSecret:            getEnv("AUTH_JWT_SECRET", "dev-secret-change-me"),
		DatabaseURL:          getEnv("AUTH_DATABASE_URL", "postgres://auth:auth@localhost:5432/auth?sslmode=disable"),
		AccessTokenTTL:       getDuration("AUTH_ACCESS_TTL", 7*24*time.Hour),
		RefreshTokenTTL:      getDuration("AUTH_REFRESH_TTL", 30*24*time.Hour),
		MagicLinkTTL:         getDuration("AUTH_MAGIC_LINK_TTL", 10*time.Minute),
		MagicLinkResendDelay: getDuration("AUTH_MAGIC_LINK_RESEND_DELAY", 60*time.Second),
		MagicLinkSendLimit:   getInt("AUTH_MAGIC_LINK_SEND_LIMIT", 5),
		LoginAttemptsPerHour: getInt("AUTH_LOGIN_ATTEMPTS_PER_HOUR", 5),
		LoginCooldown:        getDuration("AUTH_LOGIN_COOLDOWN", time.Minute),
		LockoutDuration:      getDuration("AUTH_LOCKOUT_DURATION", 15*time.Minute),
		EmailSender:          getEnv("AUTH_EMAIL_SENDER", "security@hrrec.ai"),
		SendGridAPIKey:       os.Getenv("AUTH_SENDGRID_API_KEY"),
		SendGridFromEmail:    getEnv("AUTH_SENDGRID_FROM_EMAIL", "security@hrrec.ai"),
		SendGridFromName:     getEnv("AUTH_SENDGRID_FROM_NAME", "HR REC AI"),
		TwilioAccountSID:     os.Getenv("AUTH_TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:      os.Getenv("AUTH_TWILIO_AUTH_TOKEN"),
		TwilioFromNumber:     os.Getenv("AUTH_TWILIO_FROM_NUMBER"),
		WebAuthnRPID:         getEnv("AUTH_WEBAUTHN_RPID", "localhost"),
		WebAuthnOrigin:       getEnv("AUTH_WEBAUTHN_ORIGIN", "http://localhost:5173"),
	}

	if cfg.JWTSecret == "" {
		log.Fatal("AUTH_JWT_SECRET cannot be empty")
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("AUTH_DATABASE_URL cannot be empty")
	}
 if cfg.WebAuthnRPID == "" {
		log.Fatal("AUTH_WEBAUTHN_RPID cannot be empty")
	}
 if cfg.WebAuthnOrigin == "" {
		log.Fatal("AUTH_WEBAUTHN_ORIGIN cannot be empty")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if value, ok := os.LookupEnv(key); ok {
		d, err := time.ParseDuration(value)
		if err != nil {
			log.Printf("invalid duration for %s: %v", key, err)
			return fallback
		}
		return d
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.Atoi(value)
		if err != nil {
			log.Printf("invalid int for %s: %v", key, err)
			return fallback
		}
		return i
	}
	return fallback
}
