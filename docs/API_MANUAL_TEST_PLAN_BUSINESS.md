# API Manual Test Plan — Business

Business-specific endpoints. See [index](API_MANUAL_TEST_PLAN_INDEX.md) for prerequisites and shared info.

**Base URL:** `http://localhost:3000`

---

## Business Journeys & Flows

### Journey 1: Business Onboarding

```mermaid
sequenceDiagram
    participant Tester
    participant API
    participant DB

    Tester->>API: POST /businesses/register
    API->>DB: Insert business
    API-->>Tester: 201 { business_id }

    Tester->>API: POST /businesses/login
    API-->>Tester: 200 { access_token }

    Tester->>API: GET /businesses/me
    API-->>Tester: 200 { profile }

    Tester->>API: GET /businesses/wallets
    API-->>Tester: 200 [ wallets ]
```

### Journey 2: Receive Payment from Customer (GeoPay)

```mermaid
flowchart TB
    subgraph Setup
        S1[Business subscribes to GeoPay plan]
        S2[Business has polygon/location]
    end

    subgraph CustomerAction
        C1[Customer at store]
        C2[POST /transfers is_geopay: true]
        C3[recipient_business_id = Business]
    end

    subgraph Result
        R1[Transfer completes]
        R2[Business wallet credited]
        R3[Product movement tracked if product_id]
    end

    S1 --> C1
    S2 --> C1
    C1 --> C2
    C2 --> C3
    C3 --> R1
    R1 --> R2
    R2 --> R3
```

### Journey 3: Business → Customer Refund / Payout

```mermaid
sequenceDiagram
    participant Business
    participant API
    participant Customer

    Business->>API: POST /transfers { recipient_customer_id, amount }
    API->>API: Resolve sender from auth (business)
    API->>API: Post journal, create transaction
    API-->>Business: 200 { reference }

    Customer->>API: GET /transactions/{ref}
    API-->>Customer: 200 { transaction details }
```

### Journey 4: Funding → Statements

```mermaid
flowchart LR
    A[Initiate funding] --> B[Admin settles]
    B --> C[Balance updated]
    C --> D[Transactions listed]
    D --> E[Generate statement]
    E --> F[Get statement lines]
```

### Journey 5: GeoPay Subscription Flow

```mermaid
sequenceDiagram
    participant Business
    participant API

    Business->>API: POST /businesses/subscriptions (type=geopay)
    API-->>Business: 200 { subscription }

    Business->>API: GET /businesses/invoices/upcoming?type=geopay
    API-->>Business: 200 { upcoming invoice }

    Note over Business,API: Cron/worker collects debt on transfer completion
```

---

## 1. Authentication

### 1.1 Business Registration
```bash
BUSINESS_RESP=$(curl -s -X POST http://localhost:3000/api/v1/businesses/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "marketsquare@gmail.com",
    "name": "Marketsquare",
    "address": "123 Main St",
    "country": "NG",
    "location": "Lagos",
    "phone_number": "+2348179373939",
    "password": "Test@Password123!",
    "category": "retail"
  }')

BUSINESS_ID=$(echo $BUSINESS_RESP | jq -r '.data.id')
echo "Business ID: $BUSINESS_ID"
```

### 1.2 Business Login
```bash
BUSINESS_RESP=$(curl -s -X POST http://localhost:3000/api/v1/businesses/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "marketsquare@gmail.com",
    "password": "Test@Password123!",
    "device_id": "test-device-biz-1",
    "client_type": "web"
  }')

BUSINESS_TOKEN=$(echo $BUSINESS_RESP | jq -r '.data.access_token')
echo "Business token: $BUSINESS_TOKEN"
```

### 1.3 Shared Auth (Logout, Sessions, Revoke)
See [Admin & System](API_MANUAL_TEST_PLAN_ADMIN_SYSTEM.md#3-shared-auth-any-authenticated-user) — use `$BUSINESS_TOKEN`.

---

## 2. Profile

### 2.1 Get Me
```bash
curl -s http://localhost:3000/api/v1/businesses/me \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

### 2.2 Update Me
```bash
curl -s -X PATCH http://localhost:3000/api/v1/businesses/me \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Business Name",
    "address": "456 New St"
  }' | jq
```

---

## 3. Wallets

```bash
curl -s "http://localhost:3000/api/v1/businesses/wallets" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/wallets/balance" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/wallets/balance?currency=NGN" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/wallets/NGN" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/wallets/NGN/ledger" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 4. Transfers

> **Requires:** `Idempotency-Key` header. Sender derived from auth. Both sender and recipient must have wallets.

### 4.1 Business → Customer
```bash
curl -s -X POST http://localhost:3000/api/v1/transfers \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: trf-$(uuidgen)" \
  -d '{
    "amount": "25.00",
    "recipient_customer_id": "'$CUSTOMER_ID'",
    "currency": "NGN",
    "country": "NG"
  }' | jq
```

### 4.2 Business → Business
```bash
curl -s -X POST http://localhost:3000/api/v1/transfers \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: trf-$(uuidgen)" \
  -d '{
    "amount": "100.00",
    "recipient_business_id": "'$BUSINESS2_ID'",
    "currency": "NGN",
    "country": "NG"
  }' | jq
```

---

## 5. Funding

> **Requires:** `Idempotency-Key` for initiate. `funding_method_id` is required (wallet, channel, provider derived from it).

### 5.1 Initiate Funding
```bash
FM_ID="<funding_method_id>"  # from GET /api/v1/businesses/funding-methods

curl -s -X POST http://localhost:3000/api/v1/businesses/funding/initiate \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: fund-biz-$(uuidgen)" \
  -d '{
    "amount": "10000.00",
    "funding_method_id": "'$FM_ID'"
  }' | jq
```

### 5.2 Get Funding Details
```bash
REFERENCE="<reference_from_initiate>"
curl -s "http://localhost:3000/api/v1/businesses/funding/$REFERENCE" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

### 5.3 Get Funding Status
```bash
curl -s "http://localhost:3000/api/v1/businesses/funding/$REFERENCE/status" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 6. Funding Methods

> **Note:** `owner_id` and `owner_type` are derived from the authenticated business; do not send them in the request body.

### 6.1 Create
```bash
curl -s -X POST http://localhost:3000/api/v1/businesses/funding-methods \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "bank_account",
    "provider": "paystack",
    "currency": "NGN",
    "country": "NG",
    "bank_code": "058",
    "account_number": "0123456789",
    "account_name": "Marketsquare",
    "label": "Business Account"
  }' | jq
```

### 6.2 List / Get / Update / Delete / Set Default
```bash
FM_ID="<funding_method_id>"
curl -s "http://localhost:3000/api/v1/businesses/funding-methods" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s -X PATCH "http://localhost:3000/api/v1/businesses/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label": "Updated Label", "is_default": true}' | jq

curl -s -X POST "http://localhost:3000/api/v1/businesses/funding-methods/$FM_ID/default" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/businesses/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 7. Mandates

```bash
curl -s -X POST http://localhost:3000/api/v1/businesses/mandates \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "bank_account_number": "0123456789",
    "bank_code": "058",
    "authorization_code": "AUTH-CODE-456",
    "country": "NG"
  }' | jq

curl -s "http://localhost:3000/api/v1/businesses/mandates" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

MANDATE_ID="<mandate_id>"
curl -s "http://localhost:3000/api/v1/businesses/mandates/$MANDATE_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/businesses/mandates/$MANDATE_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 8. Transactions

```bash
curl -s "http://localhost:3000/api/v1/businesses/transactions" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/transactions?page=1&per_page=20" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

REF="TRF-abc123..."
curl -s "http://localhost:3000/api/v1/businesses/transactions/$REF" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/transactions/$REF/history" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 9. GeoPay & Subscriptions

### 9.1 Subscribe to GeoPay Plan
```bash
curl -s -X POST "http://localhost:3000/api/v1/businesses/subscriptions" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "geopay",
    "feature": "geo_basic",
    "polygon_id": "<polygon_id>",
    "billing_cycle": "monthly"
  }' | jq
```

### 9.2 Get Upcoming Invoice
```bash
curl -s "http://localhost:3000/api/v1/businesses/invoices/upcoming?type=geopay" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 10. Statements

```bash
curl -s -X POST http://localhost:3000/api/v1/businesses/statements \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "currency": "NGN",
    "period_start": "2025-01-01",
    "period_end": "2025-12-31",
    "format": "pdf"
  }' | jq

curl -s "http://localhost:3000/api/v1/businesses/statements" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

STMT_ID=1
curl -s "http://localhost:3000/api/v1/businesses/statements/$STMT_ID" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/statements/$STMT_ID/lines" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/businesses/statements/$STMT_ID/detail" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq
```

---

## 11. Notifications

```bash
curl -s "http://localhost:3000/api/v1/notifications" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/notifications/<ID>" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" | jq

curl -s -X PUT "http://localhost:3000/api/v1/notifications/<ID>" \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "delivered"}' | jq
```

---

## 12. Fee Calculation (shared)

```bash
curl -s -X POST http://localhost:3000/api/v1/fees/calculate \
  -H "Authorization: Bearer $BUSINESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "transaction_type": "transfer",
    "amount": "1000.00",
    "currency": "NGN",
    "country": "NG"
  }' | jq
```
