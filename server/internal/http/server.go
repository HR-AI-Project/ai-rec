package http

import (
    "encoding/json"
    "net/http"
    "strconv"
    "time"

	"github.com/labstack/echo/v4"

	"github.com/hr-ai/ai-rec/auth/internal/config"
	"github.com/hr-ai/ai-rec/auth/internal/services"
	"github.com/hr-ai/ai-rec/auth/internal/tokens"
)

type Server struct {
	echo *echo.Echo
	cfg  config.Config
	auth *services.AuthService
}

func NewServer(cfg config.Config, auth *services.AuthService) *Server {
	e := echo.New()
	s := &Server{
		echo: e,
		cfg:  cfg,
		auth: auth,
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.echo.POST("/auth/send-magic-link", s.handleSendMagicLink)
	s.echo.GET("/auth/verify", s.handleVerifyMagicLink)
	s.echo.POST("/auth/mfa/enroll/totp", s.handleEnrollTOTP)
	s.echo.POST("/auth/mfa/verify", s.handleVerifyMFA)
	s.echo.POST("/auth/passkey/register", s.handleStartPasskeyRegistration)
	s.echo.POST("/auth/passkey/register/complete", s.handleCompletePasskeyRegistration)
	s.echo.POST("/auth/passkey/authenticate", s.handleStartPasskeyAuth)
	s.echo.POST("/auth/passkey/authenticate/complete", s.handleCompletePasskeyAuth)
	s.echo.POST("/auth/refresh", s.handleRefresh)
	s.echo.POST("/auth/logout", s.handleLogout)
	s.echo.GET("/admin/audit", s.handleAudit)
	s.echo.GET("/docs", s.handleSwaggerUI)
	s.echo.GET("/docs/openapi.yaml", s.handleSwaggerSpec)
}

func (s *Server) Start() error {
	return s.echo.Start(":" + s.cfg.Port)
}

type sendMagicLinkRequest struct {
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Channel string `json:"channel"`
}

func (s *Server) handleSendMagicLink(c echo.Context) error {
	var req sendMagicLinkRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}
	if req.Channel == "sms" && req.Phone == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "phone required for sms channel")
	}
	if err := s.auth.SendMagicLink(req.Email, req.Phone, req.Channel, c.RealIP(), c.Request().UserAgent()); err != nil {
		switch err {
		case services.ErrRateLimited:
			return echo.NewHTTPError(http.StatusTooManyRequests, err.Error())
		case services.ErrMissingEmail, services.ErrMissingPhone:
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	return c.JSON(http.StatusAccepted, map[string]string{
		"status":  "SENT",
		"message": "Check your email for the magic link.",
	})
}

func (s *Server) handleVerifyMagicLink(c echo.Context) error {
	token := c.QueryParam("token")
	if token == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "token is required")
	}
	session, err := s.auth.VerifyMagicLink(token, c.RealIP(), c.Request().UserAgent())
	if err != nil {
		if err == services.ErrExpired {
			return echo.NewHTTPError(http.StatusUnauthorized, "token expired or already used")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":       "MFA_REQUIRED",
		"preAuthToken": session.ID,
		"methods":      session.Methods,
	})
}

type preAuthRequest struct {
	PreAuthToken string `json:"preAuthToken"`
}

func (s *Server) handleEnrollTOTP(c echo.Context) error {
	var req preAuthRequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "preAuthToken required")
	}
	secret, uri, err := s.auth.EnrollTOTP(req.PreAuthToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{
		"secret": secret,
		"uri":    uri,
	})
}

type verifyMFARequest struct {
	PreAuthToken string `json:"preAuthToken"`
	Method       string `json:"method"`
	Code         string `json:"code"`
}

func (s *Server) handleVerifyMFA(c echo.Context) error {
	var req verifyMFARequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" || req.Method == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}
	switch req.Method {
	case "totp":
		access, refresh, err := s.auth.VerifyTOTP(req.PreAuthToken, req.Code)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
		}
		s.setSessionCookies(c, access, refresh)
		return c.JSON(http.StatusOK, map[string]string{
			"status": "AUTHENTICATED",
		})
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "unsupported method")
	}
}

func (s *Server) handleStartPasskeyRegistration(c echo.Context) error {
	var req preAuthRequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "preAuthToken required")
	}
	challenge, err := s.auth.StartPasskeyRegistration(req.PreAuthToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{
		"challenge": challenge,
	})
}

type completePasskeyRequest struct {
	PreAuthToken string `json:"preAuthToken"`
	Credential   []byte `json:"credential"`
	PublicKey    []byte `json:"publicKey"`
	SignCount    uint32 `json:"signCount"`
}

func (s *Server) handleCompletePasskeyRegistration(c echo.Context) error {
	var req completePasskeyRequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}
	if err := s.auth.CompletePasskeyRegistration(req.PreAuthToken, req.Credential, req.PublicKey, req.SignCount); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{
		"status": "PASSKEY_REGISTERED",
	})
}

func (s *Server) handleStartPasskeyAuth(c echo.Context) error {
	var req preAuthRequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "preAuthToken required")
	}
	challenge, err := s.auth.StartPasskeyAuthentication(req.PreAuthToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{
		"challenge": challenge,
	})
}

func (s *Server) handleCompletePasskeyAuth(c echo.Context) error {
	var req preAuthRequest
	if err := c.Bind(&req); err != nil || req.PreAuthToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}
	access, refresh, err := s.auth.CompletePasskeyAuthentication(req.PreAuthToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	s.setSessionCookies(c, access, refresh)
	return c.JSON(http.StatusOK, map[string]string{
		"status": "AUTHENTICATED",
	})
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

func (s *Server) handleRefresh(c echo.Context) error {
	var req refreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}
	if req.RefreshToken == "" {
		if cookie, err := c.Cookie("refresh_token"); err == nil {
			req.RefreshToken = cookie.Value
		}
	}
	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "refresh token missing")
	}
	claims, err := tokens.ParseToken(req.RefreshToken, s.cfg)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid refresh token")
	}
	access, refresh, err := s.auth.IssueTokensForUser(claims.UserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	s.setSessionCookies(c, access, refresh)
	return c.JSON(http.StatusOK, map[string]string{
		"status": "REFRESHED",
	})
}

func (s *Server) handleLogout(c echo.Context) error {
	s.clearSessionCookies(c)
	return c.JSON(http.StatusOK, map[string]string{
		"status": "LOGGED_OUT",
	})
}

func (s *Server) handleAudit(c echo.Context) error {
	limitParam := c.QueryParam("limit")
	limit := 50
	if limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil {
			limit = l
		}
	}
	events, err := s.auth.ListAudit(limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{
		"events": events,
	})
}

func (s *Server) setSessionCookies(c echo.Context, access, refresh string) {
	accessCookie := &http.Cookie{
		Name:     "access_token",
		Value:    access,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(s.cfg.AccessTokenTTL.Seconds()),
	}
	refreshCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(s.cfg.RefreshTokenTTL.Seconds()),
	}
	c.SetCookie(accessCookie)
	c.SetCookie(refreshCookie)
}

func (s *Server) clearSessionCookies(c echo.Context) {
	expired := time.Now().Add(-time.Hour)
	for _, name := range []string{"access_token", "refresh_token"} {
		cookie := &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
			Expires:  expired,
			MaxAge:   -1,
		}
		c.SetCookie(cookie)
	}
}
