package tokens

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/hr-ai/ai-rec/auth/internal/config"
	"github.com/hr-ai/ai-rec/auth/internal/models"
)

// Claims extends the standard registered claims with the application specific fields.
type Claims struct {
	UserID string `json:"uid"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// GenerateTokens creates signed access and refresh tokens for the provided user.
func GenerateTokens(user models.User, cfg config.Config) (string, string, error) {
	now := time.Now()
	accessClaims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.AccessTokenTTL)),
		},
	}
	refreshClaims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.RefreshTokenTTL)),
		},
	}

	accessToken, err := signClaims(accessClaims, cfg.JWTSecret)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := signClaims(refreshClaims, cfg.JWTSecret)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// ParseToken validates the provided token and returns claims if valid.
func ParseToken(token string, cfg config.Config) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := parsed.Claims.(*Claims); ok && parsed.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

func signClaims(claims Claims, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
