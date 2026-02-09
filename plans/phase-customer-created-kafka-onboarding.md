# Plan: Customer created → Kafka → consumer creates wallet (and account)

## Overview

When a customer is created via the API, publish a **customer.created** event to Kafka (via the outbox). A worker consumer handles the event and performs CBS onboarding: create customer wallet and, optionally, customer account. This keeps the API synchronous and minimal; onboarding is async, retriable, and consistent with existing patterns (sponsor, notification, wallet token expiry).

## Why Kafka

- **Decoupling**: Operations (customer module) does not depend on banking; the worker does.
- **Reliability**: Outbox gives at-least-once publish; consumer can retry and use inbox for idempotency.
- **Consistency**: Same pattern as other events (e.g. `wallet` for token refunds, `notification`, `sponsor`).
- **Flexibility**: Other consumers can subscribe to `customer.created` later (analytics, notifications, etc.).

## Current state

- **Topic**: `kafka.TopicCustomerCreated` (`"customer.created"`) already exists in `internal/platform/kafka/topics.go`.
- **Customer create**: `operations/customer` inserts into `customer` table only; no outbox write, no event.
- **Worker**: Has ConsumerRegistry with handlers for notification, wallet, schedule, product, points, sponsor; no `customer.created` handler yet.
- **Outbox**: API does not currently inject or use the outbox; the worker uses it for cron-triggered messages. Need to add outbox usage to the API for customer create.

## Implementation steps

### 1. API: Publish customer.created via outbox on create

**Goal**: When a customer is successfully created, write an outbox row in the **same transaction** as the customer insert so the event is reliably published.

**Options**:

- **A (recommended)**  
  - Run customer insert inside a transaction.
  - Inject a narrow “outbox writer” into the customer service (interface in operations or accept `func(tx, topic, key, payload) error`).
  - In that same transaction: insert customer, then write outbox row for `TopicCustomerCreated` with payload `{ customer_id, phone_number, country, email, first_name, last_name, kyc_level }`.
  - Commit; outbox worker later publishes to Kafka.

- **B**  
  - Keep customer insert as-is (no tx).
  - After successful insert, call `outbox.Publish(ctx, TopicCustomerCreated, customer.ID, payload, nil)` (fire-and-forget). No transactional guarantee; simpler but less reliable.

**Recommendation**: A. Use a transaction and outbox write in the same tx so we don’t have “customer exists but no event” if the process dies after insert.

**Details**:

- **Outbox in API**: Ensure the API process has outbox config and, if needed, an outbox instance used only for writing (no outbox worker in API; worker process does the polling and Kafka publish).
- **Payload**: Include at least `customer_id`, `phone_number`, `country`; add `email`, `first_name`, `last_name`, `kyc_level` so the consumer can create wallet (and account) without re-querying if desired.
- **Key**: Use `customer.ID` for idempotency and partitioning.

**Files to touch**:

- `internal/operations/customer`: service/repository to support “create in tx + outbox write in same tx” (and the outbox dependency).
- `cmd/api`: wire outbox (or outbox writer) into the customer service so it can write on create.

### 2. Worker: Consume customer.created and onboard (wallet + optional account)

**Goal**: New consumer handler for `customer.created` that creates the customer’s wallet and, if desired, customer_account, in a single serializable transaction (idempotent).

**Handler responsibilities**:

- Parse payload (customer_id, phone_number, country, etc.).
- Idempotency: use existing inbox pattern (e.g. key = `customer_id` or message key); if already processed, skip or no-op.
- In one **serializable** transaction:
  - **Wallet**: Create default customer wallet (e.g. currency from country, e.g. NGN for NG) if it does not already exist (avoid duplicate on retry).
  - **Account (optional)**: If the codebase has (or will have) customer_account creation, create it here with account_number derived from phone (e.g. national number) and same idempotency/duplicate checks.
- On success: record inbox as processed.
- On failure: do not record as processed so the message can be retried; consider DLQ after N failures (same as other consumers).

**Dependencies**:

- Consumer needs access to **banking** wallet service (and, if implemented, account service). Worker already depends on banking (journal, posting, pocket, sponsor, etc.), so adding wallet (and account) is consistent.
- No dependency from operations to banking; only the worker ties the event to CBS.

**Files to touch**:

- `internal/platform/kafka/topics.go`: Already has `TopicCustomerCreated`; ensure it is in `AllTopics()` (already is).
- `cmd/worker/consumers.go`:  
  - Add `walletService` (and optionally account service) to `ConsumerRegistry` and constructor.  
  - `Subscribe(kafka.TopicCustomerCreated, r.handleCustomerCreated)`.  
  - Implement `handleCustomerCreated`: parse payload, idempotency check, tx with wallet (and account) creation, record inbox.
- `cmd/worker/main.go`: Pass wallet service (and account if added) into `NewConsumerRegistry`.

### 3. Currency and account number

- **Currency**: Default from country (e.g. NG → NGN). Can mirror NestJS `CURRENCY[country]` in a small map in the consumer or a shared place.
- **Account number**: If customer_account is implemented, derive from phone national number (e.g. libphonenumber or equivalent in Go) to match existing behaviour where needed.

### 4. Customer account (CBS)

- **Current**: `customer_account` table exists in migrations; no Go code inserts into it. Banking interface has `CreateCustomerAccount` but no implementation.
- **Scope**: This plan can be implemented with **wallet-only** onboarding first; add **customer_account** in a follow-up (same consumer, same tx, when the account module is implemented).

## Order of work

1. **Outbox writer in API**  
   - Define a minimal interface or callback for “write outbox row in this tx” (operations must not depend on Kafka package directly; can depend on a small interface or accept a function).  
   - Implement it in cmd/api using `kafka.Outbox.Write(ctx, tx, topic, key, payload, headers)`.

2. **Customer create in transaction + outbox**  
   - Refactor customer create to run in a transaction.  
   - After insert, call the outbox writer with `TopicCustomerCreated` and payload.  
   - Wire outbox into customer service from cmd/api.

3. **Worker: handle customer.created**  
   - Add wallet (and optionally account) service to the worker’s consumer registry.  
   - Implement `handleCustomerCreated` with idempotency and wallet creation in one tx.  
   - Register handler for `TopicCustomerCreated`.

4. **(Later)** Implement customer_account creation in banking and call it from the same consumer handler in the same tx.

## Testing and rollout

- **Manual**: Create a customer via API, confirm outbox row, wait for outbox worker to publish, confirm consumer creates wallet (and optionally account).  
- **Idempotency**: Publish the same event twice (or retry); second run should not create a duplicate wallet (unique constraint or “exists” check).  
- **Failure**: Simulate consumer failure before recording inbox; message should be reprocessed and wallet created once.

## Summary

| Step | Where | What |
|------|--------|------|
| 1 | API + operations/customer | Customer create in tx; write outbox row for `customer.created` in same tx. |
| 2 | cmd/worker | Subscribe to `customer.created`; handler creates wallet (and later account) in one tx; idempotent via inbox + “already exists” checks. |
| 3 | (Later) | Implement CBS customer_account and create it in the same handler/tx. |

No direct dependency from operations to banking; event-driven flow via Kafka and existing outbox/inbox patterns.
