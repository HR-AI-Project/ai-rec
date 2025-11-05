# PRD: Passwordless Authentication System (Magic Link + Passkeys + MFA + Social Login)

## Overview
Build a secure, modern authentication system for HR REC AI that supports:

- Magic link login (email + phone)
- Passkeys (WebAuthn)
- Mandatory MFA on first login (TOTP as fallback)
- Social logins: Google, LinkedIn, Apple, GitHub
- JWT-based session handling with refresh tokens
- Email event logging & audit trail
- Secure cookies, device fingerprinting, login rate limiting

Backend: Go with Echo
Frontend: React  
Deploy: Docker  

Future roadmap: SAML/SSO, SCIM, enterprise IAM controls

---

## Goals
| Goal | Details |
|---|---|
✅ Passwordless login | Magic link + passkey |
✅ Strong security | Mandatory MFA, token hashing, rate limits |
✅ Trust-based UX | Clean flows like Apple + Notion |
✅ Multi-device-ready | Web + future mobile |
✅ Enterprise-ready | Audit logs, event hooks, future SSO |

---

## Non-Goals (for V1)
- SAML/SSO integration
- SCIM / directory sync
- Role-based admin (beyond basic audit viewer)

---

## Core Functional Requirements

### Account login methods
| Method | Required? |
|---|---|
Email magic link | Yes |
Phone magic link | Yes |
Passkey | Yes |
TOTP MFA | Yes, enforced on first login |
Social login | Google, LinkedIn, Apple, GitHub |

---

### Authentication Flow

#### Signup/Login (Magic Link + MFA)
1. User enters email/phone
2. Backend sends magic link (via SendGrid / recommended free mailer)
3. Magic link expires in **10 min**, **single-use**
4. Clicking the link verifies token → redirects to MFA screen
5. Enforce MFA enrollment (Passkey preferred, TOTP fallback)
6. After MFA success → issue session

#### Login Throttling
- 5 login attempts per hour per IP
- 60s resend cooldown, max 5, then lock 15 min

---

### Token & Session Policy
| Token | Duration |
|---|---|
Magic link | 10 min |
Access JWT | 7 days |
Refresh token | 30 days, rotation |
Storage | httpOnly, Secure, SameSite=Strict cookies |

Store magic token **hash**, not raw.

---

## System Components

### Frontend (React)
- Pages:
  - /login
  - /check-email
  - /mfa-setup
  - /mfa-verify
  - /callback (magic link return handler)
  - Admin login-log viewer
- UI tone: modern, minimal
- Support WebAuthn APIs

### Backend (Go)
- Services:
  - Magic link generator & email sender
  - Token hashing/validation
  - WebAuthn server
  - TOTP enrollment/verify
  - JWT issuance + refresh
  - Rate limiting & abuse protection
  - Audit logging
  - Social OAuth integrations

---

## API Endpoints

### `POST /auth/send-magic-link`
Request:
```json
{ "email": "user@example.com", "channel": "email|sms" }
```

### `GET /auth/verify?token=...`
Response:
```json
{
  "status": "MFA_REQUIRED",
  "preAuthToken": "...",
  "methods": ["passkey", "totp"]
}
```

### `POST /auth/mfa/enroll/totp`
Returns otpauth URI

### `POST /auth/mfa/verify`
```json
{ "method": "totp", "code": "123456" }
```

### Passkey
- `POST /auth/passkey/register`
- `POST /auth/passkey/authenticate`

### JWT session
- `POST /auth/refresh`
- `POST /auth/logout`

---

## Database Schema

### users
id, email, phone, mfa_type, created_at

### magic_links
token_hash, expires_at, used_at, ip, user_agent

### passkeys
id, user_id, public_key, sign_count, created_at

### audit_logs
event, user_id, ip, location, ua, timestamp

---

## Email Requirements
Brand: **HR REC AI**
Include device & geo, security link.

---

## Abuse Prevention
- 5 sends/hour/IP
- 60s resend
- 15m lock

---

## Compliance
GDPR, SOC2, HIPAA-ready.

---

## Acceptance Criteria
✅ Magic link works  
✅ Passkeys work  
✅ MFA required  
✅ JWT + refresh cookies secure  
✅ Audit logs  

---

## Output (Codex)
Generate:
- Go with echo backend (Magic, TOTP, Passkey, JWT)
- React frontend (flows)
- Docker setup
- Email templates
