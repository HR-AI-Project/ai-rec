# Product Requirements Document (PRD)

**HR Intelligence Platform (Multi-Domain, White-Label SaaS)**

---

## Table of Contents
1. [Overview](#overview)
2. [Goals & Non-Goals](#goals--non-goals)
3. [Target Customers & Users](#target-customers--users)
4. [SaaS & Tenant Model](#saas--tenant-model)
5. [White-Labeling Requirements](#white-labeling-requirements)
6. [Core HR Modules (V1)](#core-hr-modules-v1)
7. [Performance, Appraisals & Goals](#performance-appraisals--goals)
8. [Industry Intelligence Modules](#industry-intelligence-modules)
   - [IT / Engineering](#it--engineering)
   - [Insurance Agencies](#insurance-agencies)
   - [Logistics](#logistics)
   - [Digital Marketing](#digital-marketing)
9. [Data Ingestion & Integration Architecture](#data-ingestion--integration-architecture)
10. [Analytics & Reporting](#analytics--reporting)
11. [AI & Automation (Advisory Only)](#ai--automation-advisory-only)
12. [Security, Compliance & Audit](#security-compliance--audit)
13. [Authentication & Authorization](#authentication--authorization)
14. [APIs, Webhooks & Extensibility](#apis-webhooks--extensibility)
15. [Data Model (Logical ER)](#data-model-logical-er)
16. [Event Model](#event-model)
17. [Metrics Schemas](#metrics-schemas)
18. [Deployment Model](#deployment-model)
19. [Pricing & Entitlements](#pricing--entitlements)
20. [V1 vs V2 Scope Summary](#v1-vs-v2-scope-summary)

---

## 1. Overview

This product is a multi-tenant SaaS HR platform that combines core HR operations with industry-specific performance intelligence.

Unlike traditional HR tools, the platform evaluates employee and organizational performance using real operational data from:
- Engineering systems (DORA metrics)
- Insurance agency systems
- Logistics analytics
- Digital marketing platforms

The system supports white-label deployments, role-based access, and advisory AI insights.

---

## 2. Goals & Non-Goals

### 2.1 Goals
- Centralize HR operations and performance management
- Enable data-driven appraisals using real operational metrics
- Support multiple industries through modular intelligence layers
- Be enterprise-ready while remaining SMB-friendly
- Support white-label SaaS distribution

### 2.2 Non-Goals (Explicitly Out of Scope for V1)
- Payroll processing
- Time tracking / time clocks
- Recruitment / ATS
- Autonomous AI decision-making

---

## 3. Target Customers & Users

### 3.1 Customers
- SMBs
- Mid-market companies
- Enterprise organizations

### 3.2 Users
- HR administrators
- Managers
- Employees
- Leadership / CXOs

---

## 4. SaaS & Tenant Model
- Multi-tenant SaaS
- One organization per tenant (V1)
- Each tenant has:
  - Isolated data
  - Independent branding
  - Independent configuration
- Multi-org support is not included in V1

---

## 5. White-Labeling Requirements

Each tenant can configure:
- Logo
- Brand colors
- Custom domain
- Feature enable/disable via entitlements

Branding is fully tenant-managed.

---

## 6. Core HR Modules (V1)

### 6.1 Employee Management
- Employee profiles
- Employment lifecycle (join, role change, exit)
- Document management
- Organizational chart

### 6.2 Leave Management
- Leave policies
- Leave requests & approvals
- Leave balance tracking

### 6.3 Holidays & Calendars
- Global & custom holidays
- Team-level calendars
- Employee visibility

---

## 7. Performance, Appraisals & Goals

### 7.1 Appraisals
- Annual
- Quarterly
- Monthly

### 7.2 Reviews
- Manager → Employee
- Peer reviews
- 360° reviews

### 7.3 Goals
- OKRs
- KPIs
- Goals link directly to:
  - Promotions
  - Appraisals
  - Performance Improvement Plans (PIP)

### 7.4 Employee Self-Service

Employees can:
- View assigned KPIs
- View peer feedback
- Submit self-reviews
- View historical appraisals

---

## 8. Industry Intelligence Modules

### 8.1 IT / Engineering (DORA Metrics)

**Metrics**
- Deployment Frequency
- Lead Time for Changes
- Change Failure Rate
- Mean Time to Recovery (MTTR)

**Data Sources**
- Jira
- Bitbucket
- CI/CD tools (generic support)

---

### 8.2 Insurance Agencies

**Performance Dimensions**
- Sales
- Renewals
- Claims
- Compliance
- Agent productivity

**Data Sources**
- Salesforce
- HubSpot
- Pipedrive
- Other CRM / AMS systems (via webhook)

---

### 8.3 Logistics

**KPIs**
- Delivery SLA
- Cost per shipment
- Utilization
- Downtime

**Data Sources**
- Analytics platforms
- BI tools (PowerBI, Mixpanel, etc.)
- Generic webhook ingestion

---

### 8.4 Digital Marketing

**Metrics**
- CAC
- ROAS
- Conversion rate
- Attribution metrics

**Platforms (V1)**
- Google Ads
- Meta Ads

---

## 9. Data Ingestion & Integration Architecture

### 9.1 Ingestion Modes
1. Manual data entry (V1)
2. Native integrations (V1 & V2)
3. Generic webhook ingestion (V1)

### 9.2 Generic Webhook
- Tenant-specific endpoint
- Schema-validated payloads
- Timestamped metric ingestion
- Historical replay supported

---

## 10. Analytics & Reporting

### 10.1 Processing Model
- Batch analytics

### 10.2 Analytics Types
- Descriptive analytics
- Prescriptive analytics

### 10.3 Constraints
- No custom KPI definitions by customers
- Metrics are platform-defined and versioned

---

## 11. AI & Automation (Advisory Only)

AI provides:
- Performance insights
- Attrition risk indicators
- Goal recommendations
- Manager coaching suggestions

AI does not:
- Auto-trigger HR actions
- Make autonomous decisions

---

## 12. Security, Compliance & Audit

### 12.1 Compliance
- GDPR
- HIPAA
- SOC2
- Local labor laws (configurable)

### 12.2 Audit Logs
- All system events logged
- Immutable audit trail
- Exportable per tenant

---

## 13. Authentication & Authorization

### 13.1 Authentication
- Magic links
- Passkeys
- Email/password
- SSO:
  - Google
  - Outlook

### 13.2 Authorization
- RBAC (Role-Based Access Control)
- ABAC (Attribute-Based Access Control)

---

## 14. APIs, Webhooks & Extensibility

### 14.1 APIs
- Public REST APIs
- Tenant-scoped API keys
- Versioned endpoints

### 14.2 Webhooks
- Inbound (metric ingestion)
- Outbound (events, alerts)

---

## 15. Data Model (Logical ER)

### Core Entities

- **Tenant**
- **User**
- **Role**
- **Employee**
- **Department**
- **Goal**
- **KPI**
- **Review**
- **Appraisal**
- **Metric**
- **Integration**
- **AuditEvent**

### Relationships:
- Tenant → Users
- Employee → Goals → KPIs
- Reviews link Employees, Reviewers, Appraisals
- Metrics link to Employees, Teams, or Org

---

## 16. Event Model

**Examples:**
- `EmployeeCreated`
- `GoalAssigned`
- `ReviewSubmitted`
- `MetricIngested`
- `AppraisalCompleted`
- `AIInsightGenerated`

All events are:
- Timestamped
- Tenant-scoped
- Auditable

---

## 17. Metrics Schemas

### Example: DORA Metric

```json
{
  "metric_type": "deployment_frequency",
  "source": "bitbucket",
  "entity_type": "team | employee",
  "value": "number",
  "period": "daily | weekly | monthly",
  "timestamp": "ISO8601"
}
```

Schemas are:
- Versioned
- Validated at ingestion
- Immutable after write

---

## 18. Deployment Model

### V1
- Single global SaaS deployment

### V2
- Region-based deployments:
  - US
  - Singapore

---

## 19. Pricing & Entitlements

### Pricing Dimensions
- Per employee
- Per module
- Usage-based

### Freemium
- ≤10 employees
- Feature-limited

### Enterprise
- Custom pricing
- Module overrides
- Extended data retention

---

## 20. V1 vs V2 Scope Summary

### V1
- Core HR
- Performance & appraisals
- Manual + webhook ingestion
- Key integrations
- Batch analytics
- Advisory AI

### V2
- Additional integrations
- Region-based deployment
- Expanded industry intelligence
- Advanced analytics

---

**End of PRD v1**
