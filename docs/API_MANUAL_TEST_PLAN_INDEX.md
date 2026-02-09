# Promeys API Manual Test Plan

A comprehensive plan for manually testing the entire API using curl. The plan is split by user type:

---

## User Journeys Overview

```mermaid
flowchart TB
    subgraph Setup
        A[Health Check] --> B[Admin Login]
        B --> C[Seed DB]
    end

    subgraph Customer["Customer Journey"]
        C1[Register] --> C2[Worker: Create Wallet]
        C2 --> C3[Login]
        C3 --> C4[Get Me / Profile]
        C4 --> C5[Fund Wallet]
        C5 --> C6[Transfer / GeoPay]
        C6 --> C7[Pockets / Tokens]
    end

    subgraph Business["Business Journey"]
        B1[Register] --> B2[Login]
        B2 --> B3[Get Me / Profile]
        B3 --> B4[Fund Wallet]
        B4 --> B5[Receive Transfers]
        B5 --> B6[Statements]
    end

    C --> C1
    C --> B1
```

---

| Document | Scope |
|----------|-------|
| [Admin & System](API_MANUAL_TEST_PLAN_ADMIN_SYSTEM.md) | Health, admin auth, RBAC, fee config, chart of accounts, settle funding |
| [Customer](API_MANUAL_TEST_PLAN_CUSTOMER.md) | Customer registration, profile, wallets, transfers, funding, pockets, tokens, KYC, statements |
| [Business](API_MANUAL_TEST_PLAN_BUSINESS.md) | Business registration, profile, wallets, transfers, funding, GeoPay, statements |

---

## Base URL

`http://localhost:3000` (or your configured `APP_PORT`)

---

## Postman Collection

Import the Postman collection for automated API testing:

- **Collection:** `newman/api.postman_collection.json`
- **Environment:** `newman/local.postman_environment.json`

1. Import both files into Postman
2. Select the "Promeys Local" environment
3. Run "Customer Login", "Business Login", or "Admin Login" to auto-save tokens
4. Run requests individually or use Newman: `make newman` or `newman run newman/api.postman_collection.json -e newman/local.postman_environment.json --delay-request 500`

---

## Prerequisites

1. Run migrations: `make migrate-up`
2. Seed database: `make seed` (creates root admin: `root@promeys.com` / `Root@Promeys2024!`)
3. Start API: `make run`
4. (Optional) Start worker: `make worker` — required for wallet creation on customer registration (consumes `customer.created`)

---

## Suggested Test Flow Order

```mermaid
flowchart LR
    subgraph Order
        O1[1. Setup] --> O2[2. Onboard]
        O2 --> O3[3. Profile]
        O3 --> O4[4. Wallets]
        O4 --> O5[5. Funding]
        O5 --> O6[6. Transfers]
        O6 --> O7[7. Pockets]
        O7 --> O8[8. Mandates]
        O8 --> O9[9. Funding Methods]
        O9 --> O10[10. Transactions]
        O10 --> O11[11. Tokens]
        O11 --> O12[12. KYC]
        O12 --> O13[13. Statements]
        O13 --> O14[14. Admin]
        O14 --> O15[15. Notifications]
    end
```

1. **Setup:** Health, Admin login (see Admin & System)
2. **Onboarding:** Customer register → login, Business register → login (see Customer, Business)
3. **Profile:** Get/Update Me (customer, business)
4. **Wallets:** List wallets (ensure worker ran for wallet creation)
5. **Funding:** Initiate funding → get details/status (optional: settle via Admin)
6. **Transfers:** Register 2nd customer → transfer between them
7. **Pockets:** Create pocket → fund → withdraw (Customer only)
8. **Mandates:** Create mandate → list → cancel
9. **Funding Methods:** Create → list → update → set default
10. **Transactions:** List → get by reference → history
11. **Tokens:** Generate → redeem (Customer only)
12. **KYC:** Get requirements → get status → submit (Customer only)
13. **Statements:** Generate → list → get lines
14. **Admin:** Roles, permissions, fee configs (see Admin & System)
15. **Notifications:** List, get, update

---

## Environment Variables

Ensure `.env` or env vars are set:

- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
- `REDIS_HOST`, `REDIS_PORT`
- `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET` (or `JWT_ACCESS_SECRET`)
- `APP_PORT` (default 3000)
- `CRYPTO_KEY` (for JWT encryption)

---

## Tips

- Use `jq` for pretty JSON: `curl ... | jq`
- Store tokens in env: `export CUSTOMER_TOKEN="..."` after login
- Idempotency: Use unique `Idempotency-Key` per logical request (e.g. `uuidgen`)
- Phone: E.164 format (e.g. `+2348012345678`)
- Country: ISO 3166-1 alpha-2 (e.g. `NG`)
- Currency: ISO 4217 (e.g. `NGN`)

---

## Troubleshooting

### Funding/transfers return 200 but no transaction in DB

If you see `X-Idempotent-Replayed: true` in the response headers, the response was served from the idempotency cache. The handler did not run, so no new transaction was created. This can happen if:

1. You retried with the same `Idempotency-Key` (expected: cached response)
2. A previous request with that key failed to persist (before a fix) and the error was cached

**Fix:** Use a **new** `Idempotency-Key` for each test (e.g. `Idempotency-Key: fund-$(uuidgen)`). To clear cached idempotency responses: `redis-cli --scan --pattern "promeys:idempotency:*" | xargs redis-cli del` or `redis-cli flushdb` (clears entire Redis DB).
