# HR REC AI Authentication Stack

Modern passwordless authentication platform for HR REC AI, built from the PRD in `prd/auth-prd.md`. The project ships with a Go (Echo) backend and a React (Vite) frontend, packaged with Docker for local development.

## Project Layout

- `server/` – Go 1.21 service implementing magic link, MFA, passkey scaffolding, JWT cookies, audit logging, and rate limiting.
- `client/` – React SPA that guides users through the login, magic link callback, MFA setup, MFA verification, and an admin audit viewer.
- `docker-compose.yml` – Runs both services together; the web container proxies API requests to the Go service.

## Features (V1)

- Email or SMS magic link login with single-use, 10‑minute expiry.
- MFA setup flow enforcing either passkey or TOTP enrollment before issuing a session.
- Full WebAuthn passkey attestation + assertion lifecycle (desktop and supported mobile browsers).
- JWT access + refresh tokens stored as secure, httpOnly, SameSite=Strict cookies.
- Device/IP audit logging surfaced in the admin viewer.
- Basic rate limiting and cooldown guards for login attempts and link resends.
- PostgreSQL persistence for users, magic links, passkeys, audit trails, and pre-auth sessions.
- Social login placeholders (Google, LinkedIn, Apple, GitHub) ready for future wiring.

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+/npm
- PostgreSQL 15+ (unless using Docker)
- Docker (for containerized workflow)

### Quickstart (Makefile)

```bash
cp server/.env.example server/.env
make setup      # installs Go and Node dependencies
make dev        # builds Postgres, backend, and frontend via Docker Compose
```

Stop the stack with `make dev-down`.

### Environment

- `AUTH_DATABASE_URL` must point to your PostgreSQL instance.
- To enable transactional email, set `AUTH_SENDGRID_API_KEY`, `AUTH_SENDGRID_FROM_EMAIL`, and optionally `AUTH_SENDGRID_FROM_NAME`.
- To enable SMS delivery, set `AUTH_TWILIO_ACCOUNT_SID`, `AUTH_TWILIO_AUTH_TOKEN`, and `AUTH_TWILIO_FROM_NUMBER`.
- Passkeys require the relying-party settings `AUTH_WEBAUTHN_RPID` (e.g. `localhost`) and `AUTH_WEBAUTHN_ORIGIN` (e.g. `http://localhost:5173`).

### Backend

```bash
cd server
cp .env.example .env # adjust secrets for non-dev usage
go run ./cmd/server
```

The server automatically runs embedded SQL migrations on startup.

### Frontend

```bash
cd client
npm install
npm run dev
```

The React app proxies `/auth/*` and `/admin/*` to the Go server during development.

### Docker

```bash
docker compose up --build
```

Frontend: http://localhost:5173  
Backend API: http://localhost:8080

### API Documentation

- OpenAPI spec: `server/internal/http/docs/openapi.yaml`
- Served from the backend at [http://localhost:8080/docs/openapi.yaml](http://localhost:8080/docs/openapi.yaml)
- Interactive Swagger UI: [http://localhost:8080/docs](http://localhost:8080/docs)

## Email & SMS Providers

- **SendGrid**: When `AUTH_SENDGRID_API_KEY` is present, the backend uses SendGrid to send magic link emails; otherwise, payloads are logged.
- **Twilio**: When the Twilio credentials are present, SMS magic links are delivered through Twilio. Missing credentials fall back to console logging for development.

## API Reference

| Endpoint | Description |
| --- | --- |
| `POST /auth/send-magic-link` | Request an email/SMS magic link |
| `GET /auth/verify?token=` | Validate the link, obtain `preAuthToken` and MFA methods |
| `POST /auth/mfa/enroll/totp` | Issue a TOTP secret + otpauth URI |
| `POST /auth/mfa/verify` | Verify MFA (TOTP today, passkey hook in place) |
| `POST /auth/passkey/register` | Challenge + options for passkey registration |
| `POST /auth/passkey/authenticate` | Challenge + options for passkey authentication |
| `POST /auth/refresh` | Rotate session cookies |
| `POST /auth/logout` | Expire session cookies |
| `GET /admin/audit` | Fetch recent audit events |

> Passkey endpoints now return creation/assertion options compatible with the Web Authentication API.

## Next Steps

- Add OAuth providers (Google, LinkedIn, Apple, GitHub) to the login screen.
- Introduce Redis-backed rate limiting and session/device storage.
- Layer in integration tests plus CI to exercise the end-to-end flows.

---

Reach out if you need deeper integration details or security hardening guidance.
