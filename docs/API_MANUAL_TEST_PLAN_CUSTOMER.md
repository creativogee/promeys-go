# API Manual Test Plan — Customer

Customer-specific endpoints. See [index](API_MANUAL_TEST_PLAN_INDEX.md) for prerequisites and shared info.

**Base URL:** `http://localhost:3000`

---

## Customer Journeys & Flows

### Journey 1: New Customer Onboarding

```mermaid
sequenceDiagram
    participant Tester
    participant API
    participant DB
    participant Worker
    participant Kafka

    Tester->>API: POST /customers/register
    API->>DB: Insert customer
    API->>Kafka: Outbox: customer.created
    API-->>Tester: 201 { customer_id }

    Note over Worker,Kafka: Worker consumes customer.created
    Worker->>DB: Create wallet (NGN)
    Worker->>DB: Create customer_account (account_number = phone national)
    Worker->>DB: Inbox: processed

    Tester->>API: POST /customers/login
    API-->>Tester: 200 { access_token }

    Tester->>API: GET /customers/me
    API-->>Tester: 200 { profile }

    Tester->>API: GET /customers/wallets
    API-->>Tester: 200 [ { wallet_id, currency, balance } ]
```

### Journey 2: Transfer Money (by Account Number)

```mermaid
flowchart TB
    subgraph Pre["Pre-requisites"]
        P1[Customer A logged in]
        P2[Recipient has NGN wallet + account_number]
        P3[Both on Promeys bank_code 001]
    end

    subgraph Flow["Transfer Flow"]
        T1[POST /transfers { amount, account_number, bank_code }]
        T2[Idempotency-Key header]
        T3[API: Resolve sender from auth]
        T4[Lookup: Resolve recipient from account_number]
        T5[Service: Check balance]
        T6[Service: Post journal entry]
        T7[Return reference]
    end

    P1 --> T1
    P2 --> T1
    P3 --> T1
    T1 --> T2
    T2 --> T3
    T3 --> T4
    T4 --> T5
    T5 --> T6
    T6 --> T7
```

### Journey 3: Transfer Lookup Flow

```mermaid
sequenceDiagram
    participant Tester
    participant API
    participant Transfer
    participant Lookup
    participant DB

    Tester->>API: POST /transfers { amount, account_number, bank_code, ... }
    API->>Transfer: CreateTransfer(account_number, bank_code)
    Transfer->>Lookup: Resolve recipient
    alt Promeys (bank_code 001)
        Lookup->>DB: SELECT from customer_account OR business_account
        DB-->>Lookup: customer_id or business_id
    else NUBAN external
        Note over Lookup: Not yet implemented
    end
    Lookup-->>Transfer: recipient resolved
    Transfer->>Transfer: Post journal, create transaction
    Transfer-->>API: reference
    API-->>Tester: 200 { reference }
```

### Journey 4: GeoPay (Customer → Business at Location)

```mermaid
flowchart LR
    subgraph Customer
        C[Customer at store]
    end

    subgraph Request
        R[POST /transfers]
        R0[account_number, bank_code required]
        R1[is_geopay: true]
        R2[geopay_location: polygon_id, lat, lng]
    end

    subgraph Backend
        B1[wallet.transfer → geopay.transaction]
        B2[Store geopay_location on transaction]
        B3[Product/inventory tracking if product_id]
    end

    C --> R
    R --> R0
    R --> R1
    R --> R2
    R1 --> B1
    R2 --> B2
    B1 --> B3
```

### Journey 5: Funding Flow

```mermaid
sequenceDiagram
    participant Tester
    participant API
    participant DB
    participant Admin

    Tester->>API: POST /funding/initiate { amount, funding_method_id }
    API->>DB: Create funding record (pending)
    API-->>Tester: 200 { reference, virtual_account? }

    Tester->>API: GET /funding/{reference}
    API-->>Tester: 200 { status: pending }

    Note over Admin: Admin settles (simulate bank credit)
    Admin->>API: POST /admin/funding/settle
    API->>DB: Update funding, post journal

    Tester->>API: GET /funding/{reference}/status
    API-->>Tester: 200 { status: completed }

    Tester->>API: GET /wallets/balance
    API-->>Tester: 200 { balance updated }
```

### Journey 6: Pocket (Savings) Flow

```mermaid
flowchart TB
    A[Create pocket] --> B[Fund pocket]
    B --> C[Check balance]
    C --> D[Withdraw from pocket]
    D --> E[View ledger]
    E --> F[Close pocket]
```

### Journey 7: Token (Voucher) Flow

```mermaid
sequenceDiagram
    participant Sender
    participant API
    participant Recipient

    Sender->>API: POST /tokens { amount, currency, reference }
    API->>API: Create token (pending)
    API-->>Sender: 200 { token_code }

    Note over Sender,Recipient: Share token_code (QR, link, etc.)

    Recipient->>API: POST /tokens/redeem { token_code }
    API->>API: Transfer wallet→wallet
    API-->>Recipient: 200 { success }

    Sender->>API: GET /tokens
    API-->>Sender: 200 [ tokens with status ]
```

---

## 1. Authentication

### 1.1 Customer Registration ✅
```bash
CUSTOMER_RESP=$(curl -s -X POST http://localhost:3000/api/v1/customers/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "+2348012345678",
    "email": "customer1@test.com",
    "first_name": "Test",
    "last_name": "Customer",
    "country": "NG",
    "password": "Test@Password123!"
  }')

CUSTOMER_ID=$(echo $CUSTOMER_RESP | jq -r '.data.id')
echo "Customer ID: $CUSTOMER_ID"
```

### 1.2 Customer Login ✅
```bash
CUSTOMER_RESP=$(curl -s -X POST http://localhost:3000/api/v1/customers/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer1@test.com",
    "password": "Test@Password123!",
    "device_id": "test-device-cust-1",
    "client_type": "mobile"
  }')

CUSTOMER_TOKEN=$(echo $CUSTOMER_RESP | jq -r '.data.access_token')
echo "Customer token: $CUSTOMER_TOKEN"
```

### 1.3 Shared Auth (Logout, Sessions, Revoke)
See [Admin & System](API_MANUAL_TEST_PLAN_ADMIN_SYSTEM.md#3-shared-auth-any-authenticated-user) — use `$CUSTOMER_TOKEN`.

---

## 2. Profile

### 2.1 Get Me ✅
```bash
curl -s http://localhost:3000/api/v1/customers/me \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

### 2.2 Update Me
```bash
curl -s -X PATCH http://localhost:3000/api/v1/customers/me \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Updated",
    "last_name": "Name",
    "email": "updated@test.com"
  }' | jq
```

---

## 3. Wallets

> **Note:** Wallets are created by the worker when `customer.created` is consumed. Ensure worker is running after customer registration.

```bash
curl -s "http://localhost:3000/api/v1/customers/wallets" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/wallets/balance" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/wallets/balance?currency=NGN" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/wallets/NGN" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/wallets/NGN/ledger" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 4. Transfers

> **Requires:** `Idempotency-Key` header. Sender derived from auth. Both sender and recipient must have wallets.
>
> **Recipient:** Always specify by `account_number` + `bank_code` (Promeys: `001`). Recipient is resolved via NUBAN lookup. NUBAN external lookup later.

**Payload:**
```json
{
  "amount": "5000",
  "account_number": "8038261380",
  "bank_code": "001",
  "currency": "NGN",
  "country": "NG",
  "narration": "Food Payment",
  "reference": "01KJ0X16NXANX3G4R51PB36NJ5"
}
```

### 4.1 Customer → Customer ✅
```bash
# Get recipient's account_number from customer_account (phone national format)
# bank_code "001" for Promeys internal accounts

curl -s -X POST http://localhost:3000/api/v1/transfers \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: trf-$(uuidgen)" \
  -d '{
    "amount": "100.00",
    "account_number": "8038261380",
    "bank_code": "001",
    "currency": "NGN",
    "country": "NG",
    "narration": "Test transfer",
    "reference": "01KJ0X16NXANX3G4R51PB36NJ5"
  }' | jq

# Or with external_reference (reference auto-generated as TRF-<ulid>):
# -d '{"amount": "100.00", "account_number": "8038261380", "bank_code": "001", "currency": "NGN", "country": "NG", "external_reference": "order-123"}'
```

### 4.2 Customer → Business ✅
```bash
# Use account_number from business_account; bank_code "001" for Promeys
curl -s -X POST http://localhost:3000/api/v1/transfers \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: trf-$(uuidgen)" \
  -d '{
    "amount": "50.00",
    "account_number": "0123456789",
    "bank_code": "001",
    "currency": "NGN",
    "country": "NG",
    "narration": "Payment for order",
    "reference": "01KJ0X16NXANX3G4R51PB36NJ6"
  }' | jq
```

### 4.3 Customer → Business (GeoPay)
Location-based payment; use when customer pays a business at a physical location. Requires `account_number` + `bank_code`, `is_geopay: true`, and optional `geopay_location` for analytics.
```bash
curl -s -X POST http://localhost:3000/api/v1/transfers \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: trf-geopay-$(uuidgen)" \
  -d '{
    "amount": "50.00",
    "account_number": "0123456789",
    "bank_code": "001",
    "currency": "NGN",
    "country": "NG",
    "reference": "01KJ0X16NXANX3G4R51PB36NJ5",
    "is_geopay": true,
    "geopay_location": {
      "polygon_id": "poly-123",
      "latitude": 6.5244,
      "longitude": 3.3792,
      "name": "Store Location"
    }
  }' | jq
```

---

## 5. Funding

> **Requires:** `Idempotency-Key` for initiate. `funding_method_id` is required (wallet, channel, provider derived from it). For virtual_account: a new dynamic VA is created per initiate (soft-deleted after settlement). User can make a VA static via VA update API; then future initiates reuse that static VA.

### 5.1 Initiate Funding ✅
```bash
FM_ID="<funding_method_id>"  # from GET /api/v1/customers/funding-methods

curl -s -X POST http://localhost:3000/api/v1/customers/funding/initiate \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: fund-$(uuidgen)" \
  -d '{
    "amount": "5000.00",
    "funding_method_id": "'$FM_ID'"
  }' | jq
```

### 5.2 Get Funding Details ✅
```bash
REFERENCE="<reference_from_initiate>"
curl -s "http://localhost:3000/api/v1/customers/funding/$REFERENCE" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

### 5.3 Get Funding Status ✅
```bash
curl -s "http://localhost:3000/api/v1/customers/funding/$REFERENCE/status" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 6. Funding Methods

> **Note:** `owner_id` and `owner_type` are derived from the authenticated user; do not send them in the request body.

### 6.1 Create
```bash
# Bank account
curl -s -X POST http://localhost:3000/api/v1/customers/funding-methods \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "bank_account",
    "provider": "paystack",
    "currency": "NGN",
    "country": "NG",
    "bank_code": "058",
    "account_number": "0123456789",
    "account_name": "Test Customer",
    "label": "My Bank"
  }' | jq

# Card (include last4, expiry_month, expiry_year, card_brand)
# -d '{"type": "card", "provider": "paystack", "currency": "NGN", "country": "NG", "last4": "4242", "expiry_month": 12, "expiry_year": 2028, "card_brand": "visa", "label": "My Card"}'

# Virtual account (new dynamic VA per initiate; user can make static via VA update)
# -d '{"type": "virtual_account", "provider": "paystack", "currency": "NGN", "country": "NG", "label": "My VA"}'
```

### 6.2 List / Get / Update / Delete / Set Default
```bash
FM_ID="<funding_method_id>"
curl -s "http://localhost:3000/api/v1/customers/funding-methods" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X PATCH "http://localhost:3000/api/v1/customers/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label": "Updated Label", "is_default": true}' | jq

curl -s -X POST "http://localhost:3000/api/v1/customers/funding-methods/$FM_ID/default" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/customers/funding-methods/$FM_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 7. Mandates

```bash
curl -s -X POST http://localhost:3000/api/v1/customers/mandates \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "bank_account_number": "0123456789",
    "bank_code": "058",
    "authorization_code": "AUTH-CODE-123",
    "country": "NG"
  }' | jq

curl -s "http://localhost:3000/api/v1/customers/mandates" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/mandates?status=active&page=1&per_page=20" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

MANDATE_ID="<mandate_id>"
curl -s "http://localhost:3000/api/v1/customers/mandates/$MANDATE_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/customers/mandates/$MANDATE_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 8. Pockets (Savings)

```bash
curl -s -X POST http://localhost:3000/api/v1/customers/pockets \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Emergency Fund",
    "currency": "NGN",
    "description": "Rainy day savings"
  }' | jq

curl -s "http://localhost:3000/api/v1/customers/pockets" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

POCKET_ID=1
curl -s "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X PATCH "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Name", "description": "New desc"}' | jq

curl -s -X POST "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID/fund" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": "100.00", "narration": "Monthly savings"}' | jq

curl -s -X POST "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID/withdraw" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": "50.00", "narration": "Withdrawal"}' | jq

curl -s "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID/balance" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID/ledger" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X POST "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID/close" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/customers/pockets/$POCKET_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 9. Transactions

```bash
curl -s "http://localhost:3000/api/v1/customers/transactions" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/transactions?page=1&per_page=20" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

REF="TRF-abc123..."
curl -s "http://localhost:3000/api/v1/customers/transactions/$REF" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/transactions/$REF/history" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 10. Tokens (Vouchers)

### 10.1 Generate Token
```bash
# Wallet derived from currency. Reference: required when external_reference not provided; auto-generated when external_reference provided.
curl -s -X POST http://localhost:3000/api/v1/tokens \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "500.00",
    "country": "NG",
    "currency": "NGN",
    "reference": "tok-my-ref-001",
    "conditional": false,
    "directed": false
  }' | jq

# Or with external_reference (reference auto-generated as TOK-<ulid>):
# -d '{"amount": "500.00", "country": "NG", "currency": "NGN", "external_reference": "order-123", ...}'
```

### 10.2 Redeem Token
```bash
# Recipient must be authenticated
curl -s -X POST http://localhost:3000/api/v1/tokens/redeem \
  -H "Authorization: Bearer $CUSTOMER2_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "token_code": "<TOKEN_CODE_FROM_GENERATE>",
    "method": "scan"
  }' | jq
```

### 10.3 List / Get / Cancel Token
```bash
curl -s "http://localhost:3000/api/v1/tokens" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/tokens/lookup/code/<CODE>" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X DELETE "http://localhost:3000/api/v1/tokens/<TOKEN_ID>" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

### 10.4 Token Requests (approve/reject)
```bash
curl -s "http://localhost:3000/api/v1/tokens/<TOKEN_ID>/requests" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X POST "http://localhost:3000/api/v1/token-requests/<REQUEST_ID>/action" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"action": "approve"}' | jq

# Or reject: {"action": "reject", "rejection_reason": "Not authorized"}
```

---

## 11. KYC

### 11.1 Get Tier Requirements (Public)
```bash
curl -s "http://localhost:3000/api/v1/kyc/requirements/1" | jq
curl -s "http://localhost:3000/api/v1/kyc/requirements/2" | jq
curl -s "http://localhost:3000/api/v1/kyc/requirements/3" | jq
```

### 11.2 Get KYC Status
```bash
curl -s "http://localhost:3000/api/v1/kyc/status" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

### 11.3 Submit KYC
```bash
# KYC level is calculated from submitted data (BVN, address, documents)
curl -s -X POST http://localhost:3000/api/v1/kyc/submit \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "bvn": "22123456789",
    "nin": "12345678901",
    "address": "123 Main St, Lagos",
    "date_of_birth": "1990-01-15",
    "gender": "MALE"
  }' | jq
```

### 11.4 Submit Consent
```bash
curl -s -X POST http://localhost:3000/api/v1/kyc/consent \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "data_processing": true,
    "terms_accepted": true,
    "terms_version": "1.0"
  }' | jq
```

### 11.5 Get Daily Limits
```bash
curl -s "http://localhost:3000/api/v1/kyc/limits/daily" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 12. Statements

```bash
curl -s -X POST http://localhost:3000/api/v1/customers/statements \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "currency": "NGN",
    "period_start": "2025-01-01",
    "period_end": "2025-12-31",
    "format": "pdf"
  }' | jq

curl -s "http://localhost:3000/api/v1/customers/statements" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

STMT_ID=1
curl -s "http://localhost:3000/api/v1/customers/statements/$STMT_ID" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/statements/$STMT_ID/lines" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/customers/statements/$STMT_ID/detail" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq
```

---

## 13. Notifications

```bash
curl -s "http://localhost:3000/api/v1/notifications" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s "http://localhost:3000/api/v1/notifications/<ID>" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq

curl -s -X PUT "http://localhost:3000/api/v1/notifications/<ID>" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "delivered"}' | jq
```

---

## 14. Fee Calculation (shared)

```bash
curl -s -X POST http://localhost:3000/api/v1/fees/calculate \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "transaction_type": "transfer",
    "amount": "1000.00",
    "currency": "NGN",
    "country": "NG"
  }' | jq
```
