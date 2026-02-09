# Account Lookup

## Purpose

Account lookup exists for the **Nigerian banking flow**, not as a NestJS copy. The standard flow is:

1. User enters account number + bank
2. **Lookup** confirms the recipient and returns account name
3. User sees and confirms the recipient
4. User proceeds to **transfer** with the confirmed details

## Lookup API

- **Always** `account_number` + `bank_code`
- Promeys (001): lookup against `customer_account` and `business_account`
- Returns `account_name`, `customer_id` or `business_id` for the follow-up transfer
- External banks: NIBSS partner lookup (TODO: with cache for cost savings)

## Transfer

- Accepts `account_number` + `bank_code` OR `recipient_customer_id` / `recipient_business_id` (from lookup result)
