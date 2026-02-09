-- =====================================================
-- PROMEYS CORE BANKING SYSTEM - DOWN MIGRATION
-- =====================================================
-- Reverses 000001_core_banking_system.up.sql
-- Drop in reverse order of creation

-- Drop verification function
DROP FUNCTION IF EXISTS verify_migration_integrity();

-- Drop fee batch queue
DROP TRIGGER IF EXISTS trg_fbq_updated_at ON fee_batch_queue;
DROP TABLE IF EXISTS fee_batch_queue CASCADE;

-- Drop fee config (banking)
DROP TRIGGER IF EXISTS trg_fee_config_history_delete ON fee_config;
DROP TRIGGER IF EXISTS trg_fee_config_history ON fee_config;
DROP TRIGGER IF EXISTS trg_fee_config_updated_at ON fee_config;
DROP TABLE IF EXISTS fee_config CASCADE;
DROP FUNCTION IF EXISTS create_fee_config_history();
DROP FUNCTION IF EXISTS create_fee_config_history_on_delete();
DROP FUNCTION IF EXISTS get_active_fee_config(VARCHAR, VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS generate_ulid();

-- Drop financial report
DROP TABLE IF EXISTS financial_report CASCADE;

-- Drop pocket functions
DROP FUNCTION IF EXISTS get_pocket_balance(BIGINT);
DROP FUNCTION IF EXISTS get_customer_total_pocket_balance(VARCHAR, VARCHAR);

-- Drop KYC functions and tables
DROP FUNCTION IF EXISTS get_kyc_tier_requirements(INTEGER);
DROP TABLE IF EXISTS kyc_audit_log CASCADE;
DROP FUNCTION IF EXISTS get_effective_balance_for_limits(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_outstanding_token_exposure(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS reverse_transaction_limit(VARCHAR, VARCHAR, VARCHAR, DECIMAL, DATE);
DROP FUNCTION IF EXISTS enforce_transaction_limit(VARCHAR, VARCHAR, INTEGER, VARCHAR, DECIMAL, DECIMAL, DATE);
DROP FUNCTION IF EXISTS check_transaction_limit(VARCHAR, VARCHAR, INTEGER, VARCHAR, DECIMAL, DECIMAL, DATE);
DROP TRIGGER IF EXISTS trg_transaction_limit_updated_at ON transaction_limit;
DROP TABLE IF EXISTS transaction_limit CASCADE;

-- Drop virtual account
DROP TRIGGER IF EXISTS trg_va_updated_at ON virtual_account;
DROP TABLE IF EXISTS virtual_account CASCADE;

-- Drop funding method
DROP TRIGGER IF EXISTS update_funding_method_updated_at ON funding_method;
DROP TABLE IF EXISTS funding_method CASCADE;

-- Drop performance indexes
DROP INDEX IF EXISTS idx_tl_recent_transactions;
DROP INDEX IF EXISTS idx_je_posted_entries;

-- Drop validation triggers and functions
DROP TRIGGER IF EXISTS trg_validate_business_lien_placement ON business_wallet_lien;
DROP TRIGGER IF EXISTS trg_validate_customer_lien_placement ON customer_wallet_lien;
DROP TRIGGER IF EXISTS trg_validate_wallet_debit_balance ON journal_entry_line;
DROP TRIGGER IF EXISTS trg_validate_journal_balance ON journal_entry_line;
DROP FUNCTION IF EXISTS validate_lien_placement();
DROP FUNCTION IF EXISTS validate_wallet_debit_with_liens();
DROP FUNCTION IF EXISTS validate_journal_entry_balance();

-- Drop views
DROP VIEW IF EXISTS income_statement;
DROP VIEW IF EXISTS balance_sheet;
DROP VIEW IF EXISTS trial_balance;

-- Drop audit triggers and table
DROP TRIGGER IF EXISTS audit_general_ledger ON general_ledger;
DROP TRIGGER IF EXISTS audit_journal_entry ON journal_entry;
DROP TRIGGER IF EXISTS audit_chart_of_account ON chart_of_account;
DROP FUNCTION IF EXISTS audit_trigger_func();
DROP TABLE IF EXISTS change_log CASCADE;

-- Drop reconciliation functions
DROP FUNCTION IF EXISTS run_daily_reconciliations(DATE);
DROP FUNCTION IF EXISTS verify_trial_balance();
DROP FUNCTION IF EXISTS reconcile_customer_wallets(DATE);

-- Drop exchange rate functions
DROP FUNCTION IF EXISTS get_latest_exchange_rate(VARCHAR, VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_exchange_rate(VARCHAR, VARCHAR, VARCHAR, DATE);

-- Drop core posting function
DROP FUNCTION IF EXISTS post_journal_entry(VARCHAR, VARCHAR, TEXT, JSONB, VARCHAR, JSONB, BIGINT, INTEGER);

-- Drop transaction anchor index (before table drop)
DROP INDEX IF EXISTS idx_tl_anchor_reference;

-- Drop transaction state tracking
DROP TRIGGER IF EXISTS trg_track_transaction_initial_state ON transaction;
DROP TRIGGER IF EXISTS trg_track_transaction_state_change ON transaction;
DROP FUNCTION IF EXISTS track_transaction_initial_state();
DROP FUNCTION IF EXISTS track_transaction_state_change();
DROP TABLE IF EXISTS transaction_history CASCADE;

-- Drop reconciliation tables
DROP TRIGGER IF EXISTS trg_rr_updated_at ON reconciliation_record;
DROP TRIGGER IF EXISTS trg_ri_updated_at ON reconciliation_item;
DROP TABLE IF EXISTS reconciliation_exception_item CASCADE;
DROP TABLE IF EXISTS reconciliation_item CASCADE;
DROP TABLE IF EXISTS reconciliation_record CASCADE;

-- Drop shadow nostro ledger
DROP TRIGGER IF EXISTS trg_snl_updated_at ON shadow_nostro_ledger;
DROP TABLE IF EXISTS shadow_nostro_ledger CASCADE;

-- Drop sponsor tables
DROP TRIGGER IF EXISTS trg_si_updated_at ON sponsor_instruction;
DROP TRIGGER IF EXISTS trg_sna_updated_at ON sponsor_nostro_account;
DROP TABLE IF EXISTS sponsor_instruction CASCADE;
DROP TABLE IF EXISTS sponsor_nostro_account CASCADE;
DROP TABLE IF EXISTS sponsor CASCADE;

-- Drop fee ledger
DROP TABLE IF EXISTS fee_ledger CASCADE;

-- Drop transaction table
DROP TRIGGER IF EXISTS trg_tl_updated_at ON transaction;
DROP TABLE IF EXISTS transaction CASCADE;

-- Drop business wallet lien
DROP TRIGGER IF EXISTS trg_bwl_updated_at ON business_wallet_lien;
DROP TABLE IF EXISTS business_wallet_lien CASCADE;

-- Drop business document
DROP TRIGGER IF EXISTS trg_bd_updated_at ON business_document;
DROP TABLE IF EXISTS business_document CASCADE;

-- Drop customer wallet lien
DROP TRIGGER IF EXISTS trg_cwl_updated_at ON customer_wallet_lien;
DROP TABLE IF EXISTS customer_wallet_lien CASCADE;

-- Drop statement
DROP TRIGGER IF EXISTS trg_statement_updated_at ON statement;
DROP TABLE IF EXISTS statement CASCADE;

-- Drop customer document
DROP TRIGGER IF EXISTS trg_cd_updated_at ON customer_document;
DROP TABLE IF EXISTS customer_document CASCADE;

-- Drop business wallet functions and ledger
DROP FUNCTION IF EXISTS get_business_available_balance(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_business_wallet_balances(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_business_balance(VARCHAR, VARCHAR);
DROP TABLE IF EXISTS business_wallet_ledger CASCADE;

-- Drop business wallet
DROP TRIGGER IF EXISTS trg_bw_updated_at ON business_wallet;
DROP TABLE IF EXISTS business_wallet CASCADE;

-- Drop business account
DROP TRIGGER IF EXISTS trg_ba_updated_at ON business_account;
DROP TRIGGER IF EXISTS trg_encrypt_business_account_sensitive_fields ON business_account;
DROP VIEW IF EXISTS business_account_decrypted;
DROP FUNCTION IF EXISTS encrypt_business_account_sensitive_fields();
DROP TABLE IF EXISTS business_account CASCADE;

-- Drop customer account
DROP TRIGGER IF EXISTS trg_ca_updated_at ON customer_account;
DROP TRIGGER IF EXISTS trg_encrypt_customer_account_sensitive_fields ON customer_account;
DROP VIEW IF EXISTS customer_account_decrypted;
DROP FUNCTION IF EXISTS encrypt_customer_account_sensitive_fields();
DROP TABLE IF EXISTS customer_account CASCADE;

-- Drop lien functions
DROP FUNCTION IF EXISTS expire_old_liens();
DROP FUNCTION IF EXISTS release_business_wallet_lien(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS place_business_wallet_lien(VARCHAR, VARCHAR, DECIMAL, VARCHAR, VARCHAR, VARCHAR, VARCHAR, TIMESTAMPTZ, VARCHAR, JSONB);
DROP FUNCTION IF EXISTS release_customer_wallet_lien(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS place_customer_wallet_lien(VARCHAR, VARCHAR, DECIMAL, VARCHAR, VARCHAR, VARCHAR, VARCHAR, TIMESTAMPTZ, VARCHAR, JSONB);

-- Drop customer wallet functions and ledger
DROP FUNCTION IF EXISTS get_customer_available_balance(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_customer_wallet_balances(VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_customer_balance(VARCHAR, VARCHAR);
DROP TABLE IF EXISTS customer_wallet_ledger CASCADE;

-- Drop customer wallet
DROP TRIGGER IF EXISTS trg_cw_updated_at ON customer_wallet;
DROP TABLE IF EXISTS customer_wallet CASCADE;

-- Drop schedule execution and schedule
DROP TABLE IF EXISTS schedule_execution CASCADE;
DROP TRIGGER IF EXISTS update_schedule_updated_at ON schedule;
DROP TABLE IF EXISTS schedule CASCADE;

-- Drop customer pocket ledger
DROP TABLE IF EXISTS customer_pocket_ledger CASCADE;

-- Drop customer pocket
DROP TRIGGER IF EXISTS trg_cp_updated_at ON customer_pocket;
DROP TABLE IF EXISTS customer_pocket CASCADE;

-- Drop pocket schedule
DROP TRIGGER IF EXISTS trg_ps_updated_at ON pocket_schedule;
DROP TABLE IF EXISTS pocket_schedule CASCADE;

-- Drop posting rule
DROP TRIGGER IF EXISTS trg_pr_updated_at ON posting_rule;
DROP TABLE IF EXISTS posting_rule CASCADE;

-- Drop GL update trigger and function
DROP TRIGGER IF EXISTS trg_update_gl_on_posting ON journal_entry_line;
DROP FUNCTION IF EXISTS update_gl_on_posting();

-- Drop general ledger
DROP TRIGGER IF EXISTS trg_gl_updated_at ON general_ledger;
DROP TABLE IF EXISTS general_ledger CASCADE;

-- Drop journal entry line
DROP TABLE IF EXISTS journal_entry_line CASCADE;

-- Drop journal entry
DROP TRIGGER IF EXISTS trg_je_updated_at ON journal_entry;
DROP TABLE IF EXISTS journal_entry CASCADE;

-- Drop exchange rate
DROP TABLE IF EXISTS exchange_rate CASCADE;

-- Drop chart of account
DROP TRIGGER IF EXISTS trg_coa_updated_at ON chart_of_account;
DROP TABLE IF EXISTS chart_of_account CASCADE;

-- Drop encryption functions
DROP FUNCTION IF EXISTS decrypt_jsonb_field(TEXT);
DROP FUNCTION IF EXISTS encrypt_jsonb_field(JSONB);
DROP FUNCTION IF EXISTS get_encryption_iv();
DROP FUNCTION IF EXISTS get_encryption_key();

-- Drop updated_at helper function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop extensions (keep for other migrations)
-- DROP EXTENSION IF EXISTS "pgcrypto";
-- DROP EXTENSION IF EXISTS "uuid-ossp";
