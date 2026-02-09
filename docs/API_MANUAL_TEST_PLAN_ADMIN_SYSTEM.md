# API Manual Test Plan — Admin & System

Admin and system-level endpoints. See [index](API_MANUAL_TEST_PLAN_INDEX.md) for prerequisites and shared info.

**Base URL:** `http://localhost:3000`

---

## Admin & System Flows

### Setup Flow

```mermaid
flowchart TB
    H[Health Check] --> M[migrate-up]
    M --> S[make seed]
    S --> A[Admin Login]
    A --> R[RBAC: roles, permissions]
```

### Funding Settlement Flow

```mermaid
sequenceDiagram
    participant Customer
    participant API
    participant Admin

    Customer->>API: POST /funding/initiate
    API-->>Customer: 200 { reference }

    Note over Admin: Simulate bank credit
    Admin->>API: POST /admin/funding/settle { reference }
    API->>API: Post journal, update wallet
    API-->>Admin: 200

    Customer->>API: GET /wallets/balance
    API-->>Customer: 200 { updated balance }
```

---

## 1. Health & System

### 1.1 Health Check
```bash
curl -s http://localhost:3000/health | jq
```

### 1.2 Swagger Docs
```bash
# Open in browser: http://localhost:3000/swagger/index.html
```

---

## 2. Admin Authentication

### 2.1 Admin Login
```bash
ADMIN_RESP=$(curl -s -X POST http://localhost:3000/api/v1/admins/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "root@promeys.com",
    "password": "Root@Promeys2024!",
    "device_id": "test-device-admin-1",
    "client_type": "web"
  }')

ADMIN_TOKEN=$(echo $ADMIN_RESP | jq -r '.data.access_token')
echo "Admin token: $ADMIN_TOKEN"
```

---

## 3. Shared Auth (any authenticated user)

### 3.1 Token Refresh
```bash
# Mobile: pass refresh_token in body
curl -s -X POST http://localhost:3000/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<REFRESH_TOKEN_FROM_LOGIN>"}' | jq

# Web: refresh token in httpOnly cookie (use -c/-b for cookies)
```

### 3.2 Logout
```bash
curl -s -X POST http://localhost:3000/api/v1/auth/logout \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

### 3.3 Get Sessions
```bash
curl -s http://localhost:3000/api/v1/auth/sessions \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

### 3.4 Revoke Session
```bash
curl -s -X DELETE "http://localhost:3000/api/v1/auth/sessions/<SESSION_ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 4. Admin CRUD

```bash
curl -s -X POST http://localhost:3000/api/v1/admins \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin2@promeys.com",
    "password": "Admin@Pass123!",
    "first_name": "Admin",
    "last_name": "Two"
  }' | jq

curl -s "http://localhost:3000/api/v1/admins" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/admins/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s -X PATCH "http://localhost:3000/api/v1/admins/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"first_name": "Updated"}' | jq

curl -s -X DELETE "http://localhost:3000/api/v1/admins/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 5. Roles

```bash
curl -s -X POST http://localhost:3000/api/v1/roles \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Support", "description": "Support team"}' | jq

curl -s "http://localhost:3000/api/v1/roles" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/roles/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/roles/<ID>/permissions" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s -X POST "http://localhost:3000/api/v1/roles/<ROLE_ID>/permissions" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"permission_id": "<PERM_ID>"}' | jq

curl -s -X DELETE "http://localhost:3000/api/v1/roles/<ROLE_ID>/permissions/<PERMISSION_ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 6. Permissions

```bash
curl -s "http://localhost:3000/api/v1/permissions" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/permissions/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 7. Admin-Role Assignment

```bash
curl -s "http://localhost:3000/api/v1/admins/<ADMIN_ID>/roles" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s -X POST "http://localhost:3000/api/v1/admins/<ADMIN_ID>/roles" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role_id": "<ROLE_ID>"}' | jq

curl -s -X DELETE "http://localhost:3000/api/v1/admins/<ADMIN_ID>/roles/<ROLE_ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 8. Fee Config

```bash
curl -s -X POST http://localhost:3000/api/v1/fee-configs \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Transfer Fee",
    "transaction_type": "transfer",
    "country": "NG",
    "currency": "NGN",
    "fee_type": "flat",
    "amount": "10.00"
  }' | jq

curl -s "http://localhost:3000/api/v1/fee-configs" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/fee-configs/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/fee-configs/<ID>/history" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s -X PATCH "http://localhost:3000/api/v1/fee-configs/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": "15.00"}' | jq

curl -s -X DELETE "http://localhost:3000/api/v1/fee-configs/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 9. Settle Funding

Typically called by payment provider webhook. Requires auth.

```bash
REFERENCE="<reference_from_funding_initiate>"
curl -s -X POST "http://localhost:3000/api/v1/funding/$REFERENCE/settle" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{}' | jq
```

---

## 10. Chart of Accounts

```bash
curl -s "http://localhost:3000/api/v1/accounts" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/accounts/hierarchy" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/accounts/1000" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

---

## 11. Admin-Only Routes (Permission-Protected)

Require specific permissions (e.g. `customer:get`, `customer:list`, `business:get`, `account:create`):

```bash
# List customers (requires customer:list)
curl -s "http://localhost:3000/api/v1/customers" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

# Get customer by ID (requires customer:get)
curl -s "http://localhost:3000/api/v1/customers/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

# List businesses (requires business:list)
curl -s "http://localhost:3000/api/v1/businesses" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq

# Get business by ID (requires business:get)
curl -s "http://localhost:3000/api/v1/businesses/<ID>" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

Additional admin routes: Journal, Ledger, Posting, Audit, Lien, Schedule, Reconciliation, Report, Exchange, Sponsor, Plan, Joint, Product, Polygon, Analytics, Discovery (see Swagger for full list).
