-- =====================================================
-- PROMEYS CORE BANKING SYSTEM - COMPREHENSIVE MIGRATION
-- =====================================================
-- Version: 2.0 COMPLETE
-- Date: 2024-11-06
-- Description: Creates ALL tables, indexes, constraints, triggers, stored procedures,
--              and views for Promeys Core Banking
-- Based on: Complete promeys-cbs-design.md

-- =====================================================
-- 1. EXTENSIONS AND PREREQUISITES
-- =====================================================

-- Enable necessary extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "btree_gin";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements"; -- For query performance monitoring
CREATE EXTENSION IF NOT EXISTS "pgcrypto"; -- For encryption functions

-- =====================================================
-- 2. GLOBAL UTILITY FUNCTIONS
-- =====================================================

-- Updated timestamp trigger function (used by many tables)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- JSON diff helper function for audit trails
CREATE OR REPLACE FUNCTION jsonb_diff(old_data JSONB, new_data JSONB)
RETURNS JSONB AS $$
DECLARE
  v_result JSONB := '{}'::JSONB;
  v_key TEXT;
  v_old_value JSONB;
  v_new_value JSONB;
BEGIN
  -- Find changed keys
  FOR v_key IN SELECT jsonb_object_keys(new_data) LOOP
    v_old_value := old_data->v_key;
    v_new_value := new_data->v_key;

    IF v_old_value IS DISTINCT FROM v_new_value THEN
      v_result := v_result || jsonb_build_object(
        v_key, jsonb_build_object(
          'old', v_old_value,
          'new', v_new_value
        )
      );
    END IF;
  END LOOP;

  RETURN v_result;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- =====================================================
-- DUAL ENCRYPTION KEY FUNCTIONS (for key rotation support)
-- =====================================================

-- Primary encryption key (current active key)
CREATE OR REPLACE FUNCTION get_encryption_key_primary()
RETURNS TEXT AS $$
BEGIN
  -- Retrieve key from session variable set by application
  -- Application should set: SET app.encryption_key_primary = 'your-key-from-secrets-manager';
  RETURN current_setting('app.encryption_key_primary', true);
EXCEPTION
  WHEN OTHERS THEN
    RAISE EXCEPTION 'Primary encryption key not set. Application must set app.encryption_key_primary session variable.';
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Secondary encryption key (for rotation support)
CREATE OR REPLACE FUNCTION get_encryption_key_secondary()
RETURNS TEXT AS $$
BEGIN
  RETURN current_setting('app.encryption_key_secondary', true);
EXCEPTION
  WHEN OTHERS THEN
    RETURN NULL; -- Secondary key is optional
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Legacy function for backward compatibility
CREATE OR REPLACE FUNCTION get_encryption_key()
RETURNS TEXT AS $$
BEGIN
  RETURN get_encryption_key_primary();
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- =====================================================
-- JSONB ENCRYPTION/DECRYPTION FUNCTIONS
-- =====================================================

-- Encrypt JSONB field (always uses PRIMARY key)
CREATE OR REPLACE FUNCTION encrypt_jsonb_field(
  field_value JSONB
) RETURNS TEXT AS $$
DECLARE
  v_key TEXT;
BEGIN
  IF field_value IS NULL OR field_value = '{}'::jsonb THEN
    RETURN NULL;
  END IF;

  v_key := get_encryption_key_primary();

  -- Encrypt the JSON string and encode as hex
  RETURN encode(
    pgp_sym_encrypt(field_value::TEXT, v_key),
    'hex'
  );
END;
$$ LANGUAGE plpgsql;

-- Decrypt JSONB field (tries PRIMARY, falls back to SECONDARY)
CREATE OR REPLACE FUNCTION decrypt_jsonb_field(
  encrypted_text TEXT
) RETURNS JSONB AS $$
DECLARE
  v_primary_key TEXT;
  v_secondary_key TEXT;
  v_decrypted TEXT;
BEGIN
  IF encrypted_text IS NULL OR encrypted_text = '' THEN
    RETURN NULL;
  END IF;

  -- Check if already plain JSONB (during migration or if not encrypted)
  -- Encrypted hex strings are typically > 200 characters
  IF LENGTH(encrypted_text) < 200 THEN
    BEGIN
      RETURN encrypted_text::jsonb;
    EXCEPTION
      WHEN OTHERS THEN
        -- Not valid JSON, continue to decryption
    END;
  END IF;

  v_primary_key := get_encryption_key_primary();

  -- Try decrypting with primary key first
  BEGIN
    v_decrypted := pgp_sym_decrypt(decode(encrypted_text, 'hex'), v_primary_key);
    RETURN v_decrypted::jsonb;
  EXCEPTION
    WHEN OTHERS THEN
      -- Primary key failed, try secondary key
      v_secondary_key := get_encryption_key_secondary();

      IF v_secondary_key IS NOT NULL THEN
        BEGIN
          v_decrypted := pgp_sym_decrypt(decode(encrypted_text, 'hex'), v_secondary_key);
          RETURN v_decrypted::jsonb;
        EXCEPTION
          WHEN OTHERS THEN
            RAISE EXCEPTION 'Failed to decrypt with both primary and secondary keys';
        END;
      ELSE
        RAISE EXCEPTION 'Failed to decrypt with primary key and no secondary key available';
      END IF;
  END;
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- 3. CHART OF ACCOUNTS
-- =====================================================

CREATE TABLE chart_of_account (
    id BIGSERIAL PRIMARY KEY,
    account_code VARCHAR(20) UNIQUE NOT NULL,
    account_name VARCHAR(200) NOT NULL,
    account_name_ar VARCHAR(200),
    account_type VARCHAR(50) NOT NULL CHECK (account_type IN ('asset', 'liability', 'equity', 'revenue', 'expense')),
    account_class VARCHAR(10) NOT NULL CHECK (account_class IN ('1', '2', '3', '4', '5', '6', '7', '8', '9')),
    level_1 VARCHAR(10) NOT NULL,
    level_2 VARCHAR(10),
    level_3 VARCHAR(10),
    level_4 VARCHAR(10),
    level_5 VARCHAR(10),
    parent_account_code VARCHAR(20),
    normal_balance VARCHAR(10) NOT NULL CHECK (normal_balance IN ('debit', 'credit')),
    is_control_account BOOLEAN DEFAULT FALSE,
    is_suspense_account BOOLEAN DEFAULT FALSE,
    currency VARCHAR(3) DEFAULT 'NGN',
    allows_manual_entry BOOLEAN DEFAULT TRUE,
    requires_sub_ledger BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    is_system_account BOOLEAN DEFAULT FALSE,
    description TEXT,
    reconciliation_frequency VARCHAR(20),
    ifrs_classification VARCHAR(50),
    is_current BOOLEAN,
    statement_section VARCHAR(50),
    display_order INTEGER DEFAULT 0,
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_coa_parent FOREIGN KEY (parent_account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT chk_coa_hierarchy CHECK (
        CASE
            WHEN level_5 IS NOT NULL THEN level_4 IS NOT NULL
            WHEN level_4 IS NOT NULL THEN level_3 IS NOT NULL
            WHEN level_3 IS NOT NULL THEN level_2 IS NOT NULL
            WHEN level_2 IS NOT NULL THEN level_1 IS NOT NULL
            ELSE TRUE
        END
    )
);

-- Indexes
CREATE INDEX idx_coa_account_type ON chart_of_account(account_type);
CREATE INDEX idx_coa_account_class ON chart_of_account(account_class);
CREATE INDEX idx_coa_parent_account ON chart_of_account(parent_account_code);
CREATE INDEX idx_coa_is_active ON chart_of_account(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_coa_is_control ON chart_of_account(is_control_account) WHERE is_control_account = TRUE;
CREATE INDEX idx_coa_ifrs_class ON chart_of_account(ifrs_classification, is_current);
CREATE INDEX idx_coa_statement_section ON chart_of_account(statement_section);

-- Triggers
CREATE TRIGGER trg_coa_updated_at
    BEFORE UPDATE ON chart_of_account
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE chart_of_account IS 'Master list of all accounts used in the General Ledger';
COMMENT ON COLUMN chart_of_account.account_code IS 'Unique account identifier following 5-level hierarchy';
COMMENT ON COLUMN chart_of_account.ifrs_classification IS 'IFRS line item classification (e.g., cash_and_cash_equivalents, trade_receivables)';
COMMENT ON COLUMN chart_of_account.is_current IS 'TRUE for current assets/liabilities (realizable/payable within 12 months), FALSE for non-current, NULL for equity/income statement items';
COMMENT ON COLUMN chart_of_account.statement_section IS 'Cash flow statement classification: operating, investing, or financing';
COMMENT ON COLUMN chart_of_account.display_order IS 'Presentation order within IFRS-compliant financial statements';

-- =====================================================
-- 3.5. EXCHANGE RATES
-- =====================================================

CREATE TABLE exchange_rate (
    id BIGSERIAL PRIMARY KEY,
    country VARCHAR(100) NOT NULL,
    base_currency VARCHAR(3) NOT NULL,
    target_currency VARCHAR(3) NOT NULL,
    rate DECIMAL(20,8) NOT NULL,
    rate_date DATE NOT NULL,
    effective_at TIMESTAMPTZ,
    source VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uq_exchange_rate_unique UNIQUE (country, base_currency, target_currency, rate_date, effective_at)
);

-- Indexes
CREATE INDEX idx_er_country ON exchange_rate(country);
CREATE INDEX idx_er_base_target ON exchange_rate(base_currency, target_currency);
CREATE INDEX idx_er_rate_date ON exchange_rate(rate_date);
CREATE INDEX idx_er_country_base_target_date ON exchange_rate(country, base_currency, target_currency, rate_date);

-- Triggers
CREATE TRIGGER trg_er_updated_at
    BEFORE UPDATE ON exchange_rate
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE exchange_rate IS 'Daily/hourly exchange rate snapshots for multi-currency support';
COMMENT ON COLUMN exchange_rate.country IS 'Country for which this exchange rate applies';
COMMENT ON COLUMN exchange_rate.base_currency IS 'Base currency (configurable, not hardcoded to USD)';
COMMENT ON COLUMN exchange_rate.target_currency IS 'Target currency to convert to';
COMMENT ON COLUMN exchange_rate.rate IS 'Exchange rate: 1 base_currency = rate target_currency';
COMMENT ON COLUMN exchange_rate.rate_date IS 'Date for which this rate is effective';
COMMENT ON COLUMN exchange_rate.effective_at IS 'Timestamp for intraday rate updates';

-- =====================================================
-- 4. POSTING RULES CONFIGURATION
-- =====================================================

CREATE TABLE posting_rule (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    transaction_type VARCHAR(50) UNIQUE NOT NULL,
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    version INTEGER DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_pr_is_active ON posting_rule(is_active);
CREATE INDEX idx_pr_version ON posting_rule(version);

-- Triggers
CREATE TRIGGER trg_pr_updated_at
    BEFORE UPDATE ON posting_rule
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Posting Rule History Table
CREATE TABLE posting_rule_history (
    id BIGSERIAL PRIMARY KEY,
    posting_rule_id BIGINT NOT NULL,
    name VARCHAR(100) NOT NULL,
    transaction_type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    version INTEGER NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_prh_posting_rule FOREIGN KEY (posting_rule_id) REFERENCES posting_rule(id) ON DELETE CASCADE
);

-- Indexes for posting_rule_history
CREATE INDEX idx_prh_posting_rule_id ON posting_rule_history(posting_rule_id);
CREATE INDEX idx_prh_transaction_type ON posting_rule_history(transaction_type);
CREATE INDEX idx_prh_version ON posting_rule_history(version);
CREATE INDEX idx_prh_created_at ON posting_rule_history(created_at DESC);

-- Trigger function to create history record when posting_rule is updated
-- Also auto-increments version inline
CREATE OR REPLACE FUNCTION create_posting_rule_history()
RETURNS TRIGGER AS $$
BEGIN
    -- Auto-increment version
    NEW.version := OLD.version + 1;
    
    -- Create history record with old version
    INSERT INTO posting_rule_history (
        posting_rule_id,
        name,
        transaction_type,
        config,
        is_active,
        description,
        version,
        metadata
    ) VALUES (
        OLD.id,
        OLD.name,
        OLD.transaction_type,
        OLD.config,
        OLD.is_active,
        OLD.description,
        OLD.version,
        jsonb_build_object(
            'changed_by', CURRENT_USER,
            'change_reason', 'Updated via posting_rule table'
        )
    );
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger function to create history record when posting_rule is deleted
CREATE OR REPLACE FUNCTION create_posting_rule_history_on_delete()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO posting_rule_history (
        posting_rule_id,
        name,
        transaction_type,
        config,
        is_active,
        description,
        version,
        metadata
    ) VALUES (
        OLD.id,
        OLD.name,
        OLD.transaction_type,
        OLD.config,
        FALSE,
        OLD.description,
        OLD.version,
        jsonb_build_object(
            'changed_by', CURRENT_USER,
            'change_reason', 'Deleted via posting_rule table'
        )
    );
    
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

-- Triggers
CREATE TRIGGER trg_posting_rule_history
    BEFORE UPDATE ON posting_rule
    FOR EACH ROW
    EXECUTE FUNCTION create_posting_rule_history();

CREATE TRIGGER trg_posting_rule_history_delete
    AFTER DELETE ON posting_rule
    FOR EACH ROW
    EXECUTE FUNCTION create_posting_rule_history_on_delete();

-- Comments
COMMENT ON TABLE posting_rule IS 'Configuration for automated journal entry posting';
COMMENT ON TABLE posting_rule_history IS 'Historical records of all changes to posting rules for audit and compliance';
COMMENT ON FUNCTION create_posting_rule_history IS 'Automatically creates history record and increments version when posting_rule is updated';
COMMENT ON FUNCTION create_posting_rule_history_on_delete IS 'Automatically creates history record when posting_rule is deleted';

-- Seed initial posting rules
INSERT INTO posting_rule (
    name,
    transaction_type,
    config,
    is_active,
    description
)
VALUES
(
    'Funding (Bank Account) Initiated',
    'funding.bank_account.initiated',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.002',
                'debit_amount', '{{ total_amount }}',
                'line_narration', '{{ narration || ''Funding in transit via mandate'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ customer_id }}',
                'account_code', '2.01.001',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Funding initiated via mandate'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ business_id }}',
                'account_code', '2.01.002',
                'credit_amount', '{{ amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Funding initiated via mandate'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ sender_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Wallet funding fee for mandate'' }}'
            )
        )
    ),
    TRUE,
      'Initial funding posting: move funds to cash-in-transit while crediting customer or business wallet liability and recording fee revenue'
),
(
    'Funding (Bank Account) Settled',
    'funding.bank_account.settled',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.001',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Customer funds received in trust account'' }}'
            ),
            jsonb_build_object(
                'account_code', '1.01.002',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Clear cash in transit for customer funds'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '1.01.004',
                'debit_amount', '{{ sender_fee_amount }}',
                'line_narration', '{{ narration || ''Funding fee moved to operating account'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '1.01.002',
                'credit_amount', '{{ sender_fee_amount }}',
                'line_narration', '{{ narration || ''Clear fee from cash in transit'' }}'
            )
        )
    ),
    TRUE,
      'Funding settlement posting: move customer funds to trust account, fees to operating account'
),
(
    'Funding (Bank Account) Reversal',
    'funding.bank_account.reversed',
    -- Symmetric reversal of funding.bank_account.initiated. The forward rule debits
    -- 1.01.002 (cash in transit) by total_amount = amount + sender_fee_amount and credits
    -- 4.01.001 by sender_fee_amount. The reversal must claw back BOTH the principal
    -- (CR 1.01.002 amount) and the fee leg (DR 4.01.001 sender_fee_amount, CR 1.01.002
    -- sender_fee_amount). The is_fee_reversal flag tells post_journal_entry to either
    -- skip fee_ledger insertion or insert a 'reversed' row linked via reversed_fee_id.
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'condition', '{{ customer_id }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Reverse funding for mandate'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ business_id }}',
                'account_code', '2.01.002',
                'debit_amount', '{{ amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Reverse funding for mandate'' }}'
            ),
            jsonb_build_object(
                'account_code', '1.01.002',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Reverse cash in transit for failed mandate'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'debit_amount', '{{ sender_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'is_fee_reversal', true,
                'line_narration', '{{ narration || ''Claw back funding fee revenue on mandate reversal'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '1.01.002',
                'credit_amount', '{{ sender_fee_amount }}',
                'line_narration', '{{ narration || ''Clear funding fee leg from cash in transit on reversal'' }}'
            )
        )
    ),
    TRUE,
      'Funding reversal posting: unwind funding principal AND fee revenue when debit mandate fails or expires (symmetric counter-posting to funding.bank_account.initiated).'
),
(
    'Funding (Virtual Account) Settled',
    'funding.virtual_account.settled',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.001',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Funding'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ customer_id }}',
                'account_code', '2.01.001',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Funding'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ business_id }}',
                'account_code', '2.01.002',
                'credit_amount', '{{ amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Funding'' }}'
            )
        )
    ),
    TRUE,
      'Virtual account funding: credit customer or business wallet after payment confirmation'
),
(
    'Token Generation Posting',
    'token.generation',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.001',
                'debit_amount', '{{ total_amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Token generation'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.02.001',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Token amount in suspense'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ sender_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Token generation fee revenue'' }}'
            )
        )
    ),
    TRUE,
      'Debit customer wallet, park principal in token suspense, and recognize token generation fees'
),
(
    'Geo Pay Wallet Payment Posting',
    'geopay.transaction',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.001',
                'debit_amount', '{{ sender_debit }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Geo Pay'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ stamp_duty_amount > 0 }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ stamp_duty_amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'detach', true,
                'satellite_type', 'geopay.transaction.stamp_duty',
                'line_narration', '{{ narration || ''Stamp duty'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ stamp_duty_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ stamp_duty_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Stamp duty revenue'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.01.002',
                'credit_amount', '{{ amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Geo Pay'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Business inbound transfer fee for business'' }}'
            )
        )
    ),
    TRUE,
      'Geo Pay wallet-to-wallet posting capturing customer debit, business credit, and business inbound transfer fee recognition'
),
(
    'Wallet Withdrawal Posting',
    'wallet.withdrawal',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.001',
                'debit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Wallet withdrawal principal'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.02.002',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Funds held in withdrawal suspense'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ fee_amount > 0 }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ fee_amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Withdrawal fee charged'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Gross withdrawal fee revenue'' }}'
            )
        )
    ),
    TRUE,
      'Wallet withdrawal initiated: reduce wallet liability for principal and fee, recognize gross revenue'
),
(
    'Transfer Posting',
    'wallet.transfer',
    jsonb_build_object(
        'lines', jsonb_build_array(
            -- Sender business: principal debit (transfer amount only)
            jsonb_build_object(
                'condition', '{{ sender_business_id != null }}',
                'account_code', '2.01.002',
                'debit_amount', '{{ amount }}',
                'business_id', '{{ sender_business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Transfer'' }}'
            ),
            -- Sender business: fee debit (separate line so transaction history shows principal + fee)
            jsonb_build_object(
                'condition', '{{ sender_business_id != null && sender_business_fee_amount > 0 }}',
                'account_code', '2.01.002',
                'debit_amount', '{{ sender_business_fee_amount }}',
                'business_id', '{{ sender_business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Business outbound transfer fee'' }}'
            ),
            -- Sender business: fee revenue credit
            jsonb_build_object(
                'condition', '{{ sender_business_id != null && sender_business_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ sender_business_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Business outbound transfer fee revenue'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_business_id != null && stamp_duty_amount > 0 }}',
                'account_code', '2.01.002',
                'debit_amount', '{{ stamp_duty_amount }}',
                'business_id', '{{ sender_business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'detach', true,
                'satellite_type', 'wallet.transfer.stamp_duty',
                'line_narration', '{{ narration || ''Stamp duty'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_business_id != null && stamp_duty_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ stamp_duty_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Stamp duty revenue'' }}'
            ),
            -- Sender customer: principal debit (transfer amount only)
            jsonb_build_object(
                'condition', '{{ sender_customer_id != null }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ amount }}',
                'customer_id', '{{ sender_customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Transfer'' }}'
            ),
            -- Sender customer: fee debit (separate line so transaction history shows principal + fee)
            jsonb_build_object(
                'condition', '{{ sender_customer_id != null && sender_customer_fee_amount > 0 }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ sender_customer_fee_amount }}',
                'customer_id', '{{ sender_customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Customer outbound transfer fee'' }}'
            ),
            -- Sender customer: fee revenue credit
            jsonb_build_object(
                'condition', '{{ sender_customer_id != null && sender_customer_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ sender_customer_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Customer outbound transfer fee revenue'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_customer_id != null && stamp_duty_amount > 0 }}',
                'account_code', '2.01.001',
                'debit_amount', '{{ stamp_duty_amount }}',
                'customer_id', '{{ sender_customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'detach', true,
                'satellite_type', 'wallet.transfer.stamp_duty',
                'line_narration', '{{ narration || ''Stamp duty'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ sender_customer_id != null && stamp_duty_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ stamp_duty_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Stamp duty revenue'' }}'
            ),
            -- Recipient business
            jsonb_build_object(
                'condition', '{{ recipient_business_id != null }}',
                'account_code', '2.01.002',
                'credit_amount', '{{ recipient_business_net_credit }}',
                'business_id', '{{ recipient_business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Transfer'' }}'
            ),
            -- Recipient business: inbound fee revenue
            jsonb_build_object(
                'condition', '{{ recipient_business_id != null && recipient_business_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ recipient_business_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Business inbound transfer fee revenue'' }}'
            ),
            -- Recipient customer: principal credit (net of fee)
            jsonb_build_object(
                'condition', '{{ recipient_customer_id != null }}',
                'account_code', '2.01.001',
                'credit_amount', '{{ recipient_customer_net_credit }}',
                'customer_id', '{{ recipient_customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Transfer'' }}'
            ),
            -- Recipient customer: inbound fee revenue
            jsonb_build_object(
                'condition', '{{ recipient_customer_id != null && recipient_customer_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ recipient_customer_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Customer inbound transfer fee revenue'' }}'
            )
        )
    ),
    TRUE,
      'Transfer posting: principal and fee posted as separate wallet lines so transaction history shows one line for principal and one for fee'
),
(
    'Reward Claim Posting',
    'reward.claim',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.03.001',
                'debit_amount', '{{ money_amount }}',
                'line_narration', '{{ narration || ''Reward claim'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.01.002',
                'credit_amount', '{{ money_amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Reward claim'' }}'
            )
        )
    ),
    TRUE,
      'Reward claim posting: converts points to cash by debiting rewards payable and crediting business wallet'
),
(
    'Subscription Payment Posting',
    'subscription.payment',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.002',
                'debit_amount', '{{ paid_amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Subscription payment'' }}'
            ),
            jsonb_build_object(
                'account_code', '4.02.001',
                'credit_amount', '{{ paid_amount }}',
                'line_narration', '{{ narration || ''Subscription revenue for invoice'' }}'
            )
        )
    ),
    TRUE,
      'Subscription payment posting: debits business wallet and credits subscription revenue account'
),
(
    'Token Expiration Refund Posting',
    'token.expiration_refund',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.001',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Token expiration refund'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.02.001',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Token generation suspense released on expiration'' }}'
            )
        )
    ),
    TRUE,
      'Token expiration refund posting: credits customer wallet and debits token generation suspense (refund amount only, no fee)'
),
(
    'Token Redemption Posting',
    'token.redemption',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.02.001',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Token generation suspense released on redemption'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ business_id != null }}',
                'account_code', '2.01.002',
                'credit_amount', '{{ net_business_amount }}',
                'business_id', '{{ business_id }}',
                'ledger_targets', jsonb_build_array('business_wallet'),
                'line_narration', '{{ narration || ''Token redemption'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ business_id != null && recipient_fee_amount > 0 }}',
                'account_code', '4.01.001',
                'credit_amount', '{{ recipient_fee_amount }}',
                'ledger_targets', jsonb_build_array('fee'),
                'line_narration', '{{ narration || ''Business inbound transfer fee revenue (token redemption)'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ customer_id != null && business_id == null }}',
                'account_code', '2.01.001',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Token redemption'' }}'
            )
        )
    ),
    TRUE,
      'Token redemption posting: releases suspense, credits customer or business wallet, and recognizes inbound fee for businesses'
),
(
    'Pocket Funding Posting',
    'pocket.funding',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.001',
                'debit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Pocket funding'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.01.003',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_pocket'),
                'line_narration', '{{ narration || ''Pocket funding'' }}'
            )
        )
    ),
    TRUE,
      'Pocket funding posting: debits customer wallet and credits customer pocket (internal movement, no KYC check)'
),
(
    'Pocket Withdrawal Posting',
    'pocket.withdrawal',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '2.01.003',
                'debit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_pocket'),
                'line_narration', '{{ narration || ''Pocket withdrawal'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.01.001',
                'credit_amount', '{{ amount }}',
                'customer_id', '{{ customer_id }}',
                'ledger_targets', jsonb_build_array('customer_wallet'),
                'line_narration', '{{ narration || ''Pocket withdrawal'' }}'
            )
        )
    ),
    TRUE,
      'Pocket withdrawal posting: debits customer pocket and credits customer wallet (internal movement, no KYC check)'
),
(
    'Wallet Withdrawal Clearing',
    'wallet.withdrawal.clearing',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.005',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Move to settlement clearing account'' }}'
            ),
            jsonb_build_object(
                'account_code', '2.02.002',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Clear withdrawal suspense'' }}'
            )
        )
    ),
    TRUE,
      'Move withdrawal funds from suspense to settlement clearing account (fee margins are queued in confirmed step)'
),
(
    'Wallet Withdrawal Confirmed',
    'wallet.withdrawal.confirmed',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.005',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Customer withdrawal paid via sponsor bank'' }}'
            ),
            jsonb_build_object(
                'account_code', '1.01.001',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Customer funds paid from trust account'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ (sponsor_processing_fee || 0) > 0 }}',
                'account_code', '5.01.002',
                'debit_amount', '{{ sponsor_processing_fee }}',
                'line_narration', '{{ narration || ''Sponsor bank processing fee (NIBSS + commission)'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ (sponsor_processing_fee || 0) > 0 }}',
                'account_code', '1.01.001',
                'credit_amount', '{{ sponsor_processing_fee }}',
                'line_narration', '{{ narration || ''Processing fee deducted from trust account by sponsor bank'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ fee_amount > 0 && (sponsor_processing_fee || 0) > 0 }}',
                'account_code', '4.01.001',
                'debit_amount', '{{ sponsor_processing_fee }}',
                'line_narration', '{{ narration || ''Offset gross revenue by sponsor bank cost'' }}'
            ),
            jsonb_build_object(
                'condition', '{{ fee_amount > 0 && (sponsor_processing_fee || 0) > 0 }}',
                'account_code', '4.01.002',
                'credit_amount', '{{ sponsor_processing_fee }}',
                'line_narration', '{{ narration || ''Recognize net revenue (gross less sponsor cost)'' }}'
            )
        )
    ),
    TRUE,
      'Clear settlement account when bank confirms withdrawal, record sponsor bank processing fees, and recognize net revenue'
),
(
    'Fee Batch Transfer',
    'fee.batch.transfer',
    jsonb_build_object(
        'lines', jsonb_build_array(
            jsonb_build_object(
                'account_code', '1.01.004',
                'debit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Margin batch transferred to operating account'' }}'
            ),
            jsonb_build_object(
                'account_code', '1.01.001',
                'credit_amount', '{{ amount }}',
                'line_narration', '{{ narration || ''Margin funds from customer trust account'' }}'
            )
        )
    ),
    TRUE,
      'Transfer accumulated fee margins from customer trust to platform operating account'
);

-- =====================================================
-- 5. JOURNAL ENTRIES AND LINES
-- =====================================================

CREATE TABLE journal_entry (
    id BIGSERIAL PRIMARY KEY,
    entry_number VARCHAR(50) UNIQUE NOT NULL,
    reference VARCHAR(100) UNIQUE NOT NULL,
    entry_date DATE NOT NULL,
    posting_date DATE NOT NULL,
    value_date DATE NOT NULL,
    transaction_type VARCHAR(50) NOT NULL,
    source_system VARCHAR(50) DEFAULT 'promeys-core',
    narration TEXT NOT NULL,
    total_debit_amount DECIMAL(20,2) NOT NULL,
    total_credit_amount DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    exchange_rate DECIMAL(20,8),
    status VARCHAR(20) DEFAULT 'posted' CHECK (status IN ('draft', 'posted', 'reversed')),
    is_reversal BOOLEAN DEFAULT FALSE,
    reversed_entry_id BIGINT,
    reversal_reason TEXT,
    posted_by VARCHAR(255) NOT NULL,
    approved_by VARCHAR(255),
    approved_at TIMESTAMPTZ,
    posting_rule_id BIGINT,
    posting_rule_version INTEGER,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_je_reversed_entry FOREIGN KEY (reversed_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_je_posting_rule FOREIGN KEY (posting_rule_id) REFERENCES posting_rule(id),
    CONSTRAINT chk_je_positive_amounts CHECK (total_debit_amount >= 0 AND total_credit_amount >= 0),
    CONSTRAINT chk_je_reversal_link CHECK (
        (is_reversal = TRUE AND reversed_entry_id IS NOT NULL) OR
        (is_reversal = FALSE)
    )
);

CREATE TABLE journal_entry_line (
    id BIGSERIAL PRIMARY KEY,
    journal_entry_id BIGINT NOT NULL,
    line_number INTEGER NOT NULL,
    account_code VARCHAR(20) NOT NULL,
    debit_amount DECIMAL(20,2) DEFAULT 0,
    credit_amount DECIMAL(20,2) DEFAULT 0,
    balance_after_posting DECIMAL(20,2),
    customer_id VARCHAR(255),
    business_id VARCHAR(255),
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    exchange_rate DECIMAL(20,8),
    line_narration TEXT,
    cost_center VARCHAR(50),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_jel_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id) ON DELETE CASCADE,
    CONSTRAINT fk_jel_account_code FOREIGN KEY (account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT chk_jel_one_side_only CHECK (
        (debit_amount > 0 AND credit_amount = 0) OR
        (credit_amount > 0 AND debit_amount = 0)
    ),
    CONSTRAINT chk_jel_positive_amounts CHECK (debit_amount >= 0 AND credit_amount >= 0),
    CONSTRAINT uq_jel_entry_line UNIQUE (journal_entry_id, line_number)
);

-- Indexes
CREATE INDEX idx_je_entry_date ON journal_entry(entry_date);
CREATE INDEX idx_je_posting_date ON journal_entry(posting_date);
CREATE INDEX idx_je_transaction_type ON journal_entry(transaction_type);
CREATE INDEX idx_je_reference ON journal_entry(reference);
CREATE INDEX idx_je_status ON journal_entry(status);
CREATE INDEX idx_je_country ON journal_entry(country);
CREATE INDEX idx_je_currency ON journal_entry(currency);
CREATE INDEX idx_je_posting_rule ON journal_entry(posting_rule_id, posting_rule_version);
CREATE INDEX idx_je_metadata_gin ON journal_entry USING GIN(metadata);

CREATE INDEX idx_jel_journal_entry_id ON journal_entry_line(journal_entry_id);
CREATE INDEX idx_jel_account_code ON journal_entry_line(account_code);
CREATE INDEX idx_jel_customer_id ON journal_entry_line(customer_id);
CREATE INDEX idx_jel_business_id ON journal_entry_line(business_id);
CREATE INDEX idx_jel_country ON journal_entry_line(country);
CREATE INDEX idx_jel_currency ON journal_entry_line(currency);
CREATE INDEX idx_jel_created_at ON journal_entry_line(created_at);

-- Triggers
CREATE TRIGGER trg_je_updated_at
    BEFORE UPDATE ON journal_entry
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Prevent updates to posted entries.
-- The single legitimate status transition for a posted entry is posted -> reversed,
-- performed by journal.Reverse(...) once the linked reversal entry has been created.
-- All other field changes on a posted entry are still rejected.
CREATE OR REPLACE FUNCTION prevent_je_update()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.status = 'posted' THEN
        IF NEW.status <> OLD.status AND NEW.status <> 'reversed' THEN
            RAISE EXCEPTION 'Cannot modify posted journal entry. Create reversal instead.';
        END IF;

        IF NEW.entry_number <> OLD.entry_number
            OR NEW.reference <> OLD.reference
            OR NEW.entry_date <> OLD.entry_date
            OR NEW.posting_date <> OLD.posting_date
            OR NEW.value_date <> OLD.value_date
            OR NEW.transaction_type <> OLD.transaction_type
            OR NEW.source_system <> OLD.source_system
            OR NEW.narration <> OLD.narration
            OR NEW.country <> OLD.country
            OR NEW.currency <> OLD.currency
            OR NEW.exchange_rate IS DISTINCT FROM OLD.exchange_rate
            OR NEW.is_reversal <> OLD.is_reversal
            OR NEW.reversed_entry_id IS DISTINCT FROM OLD.reversed_entry_id
            OR NEW.reversal_reason IS DISTINCT FROM OLD.reversal_reason
            OR NEW.posted_by <> OLD.posted_by
            OR NEW.approved_by IS DISTINCT FROM OLD.approved_by
            OR NEW.approved_at IS DISTINCT FROM OLD.approved_at
            OR NEW.posting_rule_id IS DISTINCT FROM OLD.posting_rule_id
            OR NEW.posting_rule_version IS DISTINCT FROM OLD.posting_rule_version
            OR NEW.metadata IS DISTINCT FROM OLD.metadata
        THEN
            RAISE EXCEPTION 'Cannot modify posted journal entry. Create reversal instead.';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_je_prevent_update
    BEFORE UPDATE ON journal_entry
    FOR EACH ROW
    WHEN (OLD.status = 'posted')
    EXECUTE FUNCTION prevent_je_update();

-- Function to update journal entry totals
CREATE OR REPLACE FUNCTION update_journal_entry_totals()
RETURNS TRIGGER AS $$
DECLARE
    total_debits DECIMAL(20,2);
    total_credits DECIMAL(20,2);
BEGIN
    SELECT
        COALESCE(SUM(debit_amount), 0),
        COALESCE(SUM(credit_amount), 0)
    INTO total_debits, total_credits
    FROM journal_entry_line
    WHERE journal_entry_id = COALESCE(NEW.journal_entry_id, OLD.journal_entry_id);

    UPDATE journal_entry
    SET
        total_debit_amount = total_debits,
        total_credit_amount = total_credits,
        updated_at = CURRENT_TIMESTAMP
    WHERE id = COALESCE(NEW.journal_entry_id, OLD.journal_entry_id);

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_journal_totals
    AFTER INSERT OR UPDATE OR DELETE ON journal_entry_line
    FOR EACH ROW
    EXECUTE FUNCTION update_journal_entry_totals();

-- Comments
COMMENT ON TABLE journal_entry IS 'Header table for all journal entries - immutable once posted';
COMMENT ON TABLE journal_entry_line IS 'Detail lines for each journal entry - one per account affected';

-- =====================================================
-- 5. GENERAL LEDGER
-- =====================================================

CREATE TABLE general_ledger (
    id BIGSERIAL PRIMARY KEY,
    account_code VARCHAR(20) NOT NULL,
    account_name VARCHAR(200) NOT NULL,
    account_type VARCHAR(50) NOT NULL,
    account_class VARCHAR(10) NOT NULL,
    normal_balance VARCHAR(10) NOT NULL,
    debit_balance DECIMAL(20,2) DEFAULT 0,
    credit_balance DECIMAL(20,2) DEFAULT 0,
    net_balance DECIMAL(20,2) DEFAULT 0,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    exchange_rate DECIMAL(20,8),
    transaction_count INTEGER DEFAULT 0,
    last_journal_entry_id BIGINT,
    last_journal_entry_line_id BIGINT,
    last_updated_at TIMESTAMPTZ DEFAULT NOW(),
    opening_balance_current_month DECIMAL(20,2) DEFAULT 0,
    opening_balance_current_year DECIMAL(20,2) DEFAULT 0,

    CONSTRAINT fk_gl_chart_of_account FOREIGN KEY (account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT fk_gl_last_journal_entry FOREIGN KEY (last_journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_gl_last_journal_entry_line FOREIGN KEY (last_journal_entry_line_id) REFERENCES journal_entry_line(id),

    -- Constraints
    CONSTRAINT chk_glb_balance_calculation CHECK (
        ABS(net_balance - (debit_balance - credit_balance)) < 0.01
    )
);

-- Indexes
CREATE UNIQUE INDEX idx_gl_account_code_country_currency ON general_ledger(account_code, country, currency);
CREATE INDEX idx_gl_account_type ON general_ledger(account_type);
CREATE INDEX idx_gl_account_class ON general_ledger(account_class);
CREATE INDEX idx_gl_country ON general_ledger(country);
CREATE INDEX idx_gl_currency ON general_ledger(currency);
CREATE INDEX idx_gl_net_balance ON general_ledger(net_balance);
CREATE INDEX idx_gl_last_updated ON general_ledger(last_updated_at);

-- Function to update General Ledger balance
CREATE OR REPLACE FUNCTION update_gl_balance(
    p_account_code VARCHAR(20),
    p_country VARCHAR(100),
    p_currency VARCHAR(3),
    p_debit_amount DECIMAL(20, 2),
    p_credit_amount DECIMAL(20, 2)
)
RETURNS DECIMAL(20, 2) AS $$
DECLARE
    v_new_balance DECIMAL(20, 2);
    v_account_info RECORD;
BEGIN
    -- Get account information
    SELECT account_name, account_type, account_class, normal_balance
    INTO v_account_info
    FROM chart_of_account
    WHERE account_code = p_account_code;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Account code % not found in chart of accounts', p_account_code;
    END IF;

    -- Insert or update GL balance
    INSERT INTO general_ledger (
        account_code, account_name, account_type, account_class, normal_balance,
        country, currency, debit_balance, credit_balance, net_balance,
        transaction_count, last_updated_at
    ) VALUES (
        p_account_code,
        v_account_info.account_name,
        v_account_info.account_type,
        v_account_info.account_class,
        v_account_info.normal_balance,
        p_country,
        p_currency,
        p_debit_amount,
        p_credit_amount,
        p_debit_amount - p_credit_amount,
        1,
        CURRENT_TIMESTAMP
    )
    ON CONFLICT (account_code, country, currency) DO UPDATE SET
        debit_balance = general_ledger.debit_balance + p_debit_amount,
        credit_balance = general_ledger.credit_balance + p_credit_amount,
        net_balance = general_ledger.debit_balance + p_debit_amount - (general_ledger.credit_balance + p_credit_amount),
        transaction_count = general_ledger.transaction_count + 1,
        last_updated_at = CURRENT_TIMESTAMP;

    -- Get the updated net balance
    SELECT net_balance
    INTO v_new_balance
    FROM general_ledger
    WHERE account_code = p_account_code AND country = p_country AND currency = p_currency;

    RETURN v_new_balance;
END;
$$ LANGUAGE plpgsql;

-- Trigger to update GL when journal entry lines are posted
CREATE OR REPLACE FUNCTION update_gl_on_posting()
RETURNS TRIGGER AS $$
BEGIN
    PERFORM update_gl_balance(
        NEW.account_code,
        NEW.country,
        NEW.currency,
        NEW.debit_amount,
        NEW.credit_amount
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_gl_on_posting
    AFTER INSERT ON journal_entry_line
    FOR EACH ROW
    EXECUTE FUNCTION update_gl_on_posting();

-- Comments
COMMENT ON TABLE general_ledger IS 'Real-time General Ledger balances - updated atomically with postings';
COMMENT ON FUNCTION update_gl_balance IS 'Atomically update General Ledger balance and return new balance';

-- =====================================================
-- 6. CUSTOMER WALLETS
-- =====================================================

CREATE TABLE customer_wallet (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'frozen', 'closed')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uq_cw_customer_currency UNIQUE (customer_id, currency)
);

-- Indexes
CREATE INDEX idx_cw_customer_id ON customer_wallet(customer_id);
CREATE INDEX idx_cw_currency ON customer_wallet(currency);
CREATE INDEX idx_cw_status ON customer_wallet(status);

-- Triggers
CREATE TRIGGER trg_cw_updated_at
    BEFORE UPDATE ON customer_wallet
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE customer_wallet IS 'Customer wallets - one per currency per customer';

-- =====================================================
-- 6.5. CUSTOMER WALLET LEDGER
-- =====================================================

CREATE TABLE customer_wallet_ledger (
    id BIGSERIAL PRIMARY KEY,
    customer_wallet_id BIGINT NOT NULL,
    customer_id VARCHAR(255) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    transaction_date TIMESTAMPTZ DEFAULT NOW(),
    transaction_type VARCHAR(50) NOT NULL,
    debit_amount DECIMAL(20,2) DEFAULT 0,
    credit_amount DECIMAL(20,2) DEFAULT 0,
    balance_before DECIMAL(20,2) NOT NULL,
    balance_after DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    exchange_rate DECIMAL(20,8),
    journal_entry_id BIGINT NOT NULL,
    journal_entry_line_id BIGINT NOT NULL,
    reference VARCHAR(100) NOT NULL,
    narration TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_cwl_wallet FOREIGN KEY (customer_wallet_id) REFERENCES customer_wallet(id),
    CONSTRAINT fk_cwl_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_cwl_journal_entry_line FOREIGN KEY (journal_entry_line_id) REFERENCES journal_entry_line(id),
    CONSTRAINT chk_cwl_one_side_only CHECK (
        (debit_amount > 0 AND credit_amount = 0) OR
        (credit_amount > 0 AND debit_amount = 0)
    ),
    -- Standard banking convention for liability sub-ledgers: credit increases the
    -- balance (funds in), debit decreases it (funds out). Mirrors the GL direction
    -- on the credit-normal control account 2.01.001.
    CONSTRAINT chk_cwl_balance_calculation CHECK (
        balance_after = balance_before + credit_amount - debit_amount
    ),
    CONSTRAINT chk_cwl_non_negative_balance CHECK (balance_after >= 0)
);

-- Indexes
CREATE INDEX idx_cwl_wallet_id ON customer_wallet_ledger(customer_wallet_id);
CREATE INDEX idx_cwl_customer_id ON customer_wallet_ledger(customer_id);
CREATE INDEX idx_cwl_currency ON customer_wallet_ledger(currency);
CREATE INDEX idx_cwl_customer_currency ON customer_wallet_ledger(customer_id, currency);
CREATE INDEX idx_cwl_transaction_date ON customer_wallet_ledger(transaction_date);
CREATE INDEX idx_cwl_transaction_type ON customer_wallet_ledger(transaction_type);
CREATE INDEX idx_cwl_reference ON customer_wallet_ledger(reference);
CREATE INDEX idx_cwl_journal_entry_id ON customer_wallet_ledger(journal_entry_id);
CREATE INDEX idx_cwl_country ON customer_wallet_ledger(country);
CREATE INDEX idx_cwl_latest_balance ON customer_wallet_ledger(customer_wallet_id, id DESC);

-- =====================================================================================
-- CUSTOMER POCKET TABLES
-- =====================================================================================
-- Pockets are customer-controlled savings containers that allow users to set aside
-- money from their wallet for specific purposes. All money flows through wallet first.
-- Pockets are subject to KYC cumulative balance limits.
-- =====================================================================================

-- Customer Pocket Table
CREATE TABLE customer_pocket (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL,
    pocket_name VARCHAR(255) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'closed', 'deleted')),
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Unique index for active pockets only (allows reusing names after deletion)
CREATE UNIQUE INDEX uk_cp_customer_name_active
    ON customer_pocket(customer_id, pocket_name)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_cp_customer_id ON customer_pocket(customer_id);
CREATE INDEX idx_cp_status ON customer_pocket(status);
CREATE INDEX idx_cp_customer_currency ON customer_pocket(customer_id, currency, status);
CREATE INDEX idx_cp_deleted_at ON customer_pocket(deleted_at) WHERE deleted_at IS NOT NULL;

-- Customer Pocket Ledger Table
CREATE TABLE customer_pocket_ledger (
    id BIGSERIAL PRIMARY KEY,
    customer_pocket_id BIGINT NOT NULL,
    transaction_type VARCHAR(50) NOT NULL CHECK (transaction_type IN (
        'manual_funding',
        'manual_withdrawal',
        'schedule_funding',
        'pocket_closure'
    )),
    debit_amount DECIMAL(20,2) DEFAULT 0,
    credit_amount DECIMAL(20,2) DEFAULT 0,
    balance_before DECIMAL(20,2) NOT NULL,
    balance_after DECIMAL(20,2) NOT NULL,
    reference VARCHAR(100) NOT NULL UNIQUE,
    transaction_date DATE NOT NULL,
    journal_entry_id BIGINT,
    journal_entry_line_id BIGINT,
    schedule_id BIGINT,
    narration TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_cpl_pocket FOREIGN KEY (customer_pocket_id) REFERENCES customer_pocket(id),
    CONSTRAINT fk_cpl_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_cpl_journal_line FOREIGN KEY (journal_entry_line_id) REFERENCES journal_entry_line(id),
    CONSTRAINT chk_cpl_one_side_only CHECK (
        (debit_amount > 0 AND credit_amount = 0) OR
        (credit_amount > 0 AND debit_amount = 0)
    ),
    -- Standard banking convention: credit increases liability balance (funds in),
    -- debit decreases it (funds out). Pocket ledger already followed this convention;
    -- this CHECK was missing from the table definition until Phase 5 hardening.
    CONSTRAINT chk_cpl_balance_calculation CHECK (
        balance_after = balance_before + credit_amount - debit_amount
    ),
    CONSTRAINT chk_cpl_non_negative_balance CHECK (balance_after >= 0)
);

CREATE INDEX idx_cpl_pocket_id ON customer_pocket_ledger(customer_pocket_id);
CREATE INDEX idx_cpl_reference ON customer_pocket_ledger(reference);
CREATE INDEX idx_cpl_transaction_date ON customer_pocket_ledger(transaction_date);
CREATE INDEX idx_cpl_pocket_date ON customer_pocket_ledger(customer_pocket_id, transaction_date DESC);
CREATE INDEX idx_cpl_journal_entry ON customer_pocket_ledger(journal_entry_id) WHERE journal_entry_id IS NOT NULL;
CREATE INDEX idx_cpl_schedule_id ON customer_pocket_ledger(schedule_id) WHERE schedule_id IS NOT NULL;

-- =====================================================
-- SCHEDULE SYSTEM
-- =====================================================

-- Create schedule table
CREATE TABLE schedule (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255),
    business_id VARCHAR(255),
    category VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused')),
    trigger VARCHAR(20) NOT NULL CHECK (trigger IN ('cron', 'transaction', 'balance', 'manual')),
    frequency VARCHAR(20) CHECK (frequency IN ('daily', 'weekly', 'monthly')),
    day_of_week INTEGER CHECK (day_of_week >= 0 AND day_of_week <= 6),
    day_of_month INTEGER CHECK (day_of_month >= 1 AND day_of_month <= 31),
    time_of_day VARCHAR(5),
    next_execution_at TIMESTAMPTZ,
    last_execution_at TIMESTAMPTZ,
    config JSONB NOT NULL DEFAULT '{}',
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_schedule_owner CHECK (
        (customer_id IS NOT NULL AND business_id IS NULL) OR 
        (customer_id IS NULL AND business_id IS NOT NULL)
    )
);

-- Create indexes
CREATE INDEX idx_schedule_customer_id ON schedule(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_schedule_business_id ON schedule(business_id) WHERE business_id IS NOT NULL;
CREATE INDEX idx_schedule_category ON schedule(category);
CREATE INDEX idx_schedule_status ON schedule(status);
CREATE INDEX idx_schedule_trigger ON schedule(trigger);
CREATE INDEX idx_schedule_category_status ON schedule(category, status);
CREATE INDEX idx_schedule_category_trigger ON schedule(category, trigger);
CREATE INDEX idx_schedule_next_execution_status ON schedule(next_execution_at, status) 
    WHERE trigger = 'cron' AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_schedule_customer_category_status ON schedule(customer_id, category, status) 
    WHERE customer_id IS NOT NULL;
CREATE INDEX idx_schedule_business_category_status ON schedule(business_id, category, status) 
    WHERE business_id IS NOT NULL;
CREATE INDEX idx_schedule_active ON schedule(status) 
    WHERE status = 'active' AND deleted_at IS NULL;

-- Create schedule_execution table for execution audit trail
CREATE TABLE schedule_execution (
    id BIGSERIAL PRIMARY KEY,
    schedule_id BIGINT NOT NULL REFERENCES schedule(id) ON DELETE CASCADE,
    reference VARCHAR(255),
    execution_time TIMESTAMPTZ NOT NULL,
    amount DECIMAL(20, 2) NOT NULL,
    status VARCHAR(20) NOT NULL,
    failure_reason TEXT,
    attempts INTEGER NOT NULL DEFAULT 1,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_schedule_execution_schedule_id ON schedule_execution(schedule_id);
CREATE INDEX idx_schedule_execution_status ON schedule_execution(status);
CREATE INDEX idx_schedule_execution_execution_time ON schedule_execution(execution_time);

-- Update trigger for schedule table
CREATE TRIGGER update_schedule_updated_at
    BEFORE UPDATE ON schedule
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Note: Pocket balance is calculated from customer_pocket_ledger, not stored denormalized
-- Use get_pocket_balance() function or query ledger directly

-- Function to get current customer balance (returns available balance by default)
CREATE OR REPLACE FUNCTION get_customer_balance(p_customer_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS DECIMAL(20, 2) AS $$
BEGIN
    RETURN get_customer_available_balance(p_customer_id, p_currency);
END;
$$ LANGUAGE plpgsql;

-- Function to get customer wallet balances including liens and ledger context
CREATE OR REPLACE FUNCTION get_customer_wallet_balances(p_customer_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS JSONB AS $$
DECLARE
    v_total_balance DECIMAL(20, 2) := 0;
    v_total_liens DECIMAL(20, 2) := 0;
    v_available_balance DECIMAL(20, 2) := 0;
    v_wallet_id BIGINT;
    v_last_reference VARCHAR(100);
    v_last_transaction_at TIMESTAMPTZ;
    v_last_journal_entry_id BIGINT;
    v_last_posted_at TIMESTAMPTZ;
    v_result JSONB;
BEGIN
    -- Get wallet ID and current balance
    SELECT
        cw.id,
        COALESCE(cwl.balance_after, 0),
        cwl.reference,
        cwl.transaction_date,
        cwl.journal_entry_id,
        cwl.created_at
    INTO
        v_wallet_id,
        v_total_balance,
        v_last_reference,
        v_last_transaction_at,
        v_last_journal_entry_id,
        v_last_posted_at
    FROM customer_wallet cw
    LEFT JOIN LATERAL (
        SELECT reference,
               transaction_date,
               journal_entry_id,
               created_at,
               balance_after
        FROM customer_wallet_ledger
        WHERE customer_wallet_id = cw.id
        ORDER BY id DESC
        LIMIT 1
    ) cwl ON TRUE
    WHERE cw.customer_id = p_customer_id
      AND cw.currency = p_currency;

    -- Get total active liens for this wallet
    SELECT COALESCE(SUM(amount), 0)
    INTO v_total_liens
    FROM customer_wallet_lien
    WHERE customer_id = p_customer_id
      AND wallet_id = v_wallet_id
      AND status = 'active'
      AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP);

    -- Calculate available balance
    v_available_balance := GREATEST(v_total_balance - v_total_liens, 0);

    -- Build result
    v_result := jsonb_build_object(
        'customer_id', p_customer_id,
        'currency', p_currency,
        'wallet_id', v_wallet_id,
        'total_balance', v_total_balance,
        'total_liens', v_total_liens,
        'available_balance', v_available_balance,
        'pending_liens', 0,
        'unsettled_balance', 0,
        'has_liens', v_total_liens > 0,
        'last_transaction_reference', v_last_reference,
        'last_transaction_at', v_last_transaction_at,
        'last_journal_entry_id', v_last_journal_entry_id,
        'last_posted_at', v_last_posted_at
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to get available customer balance (what can be withdrawn)
CREATE OR REPLACE FUNCTION get_customer_available_balance(p_customer_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS DECIMAL(20, 2) AS $$
DECLARE
    v_balances JSONB;
BEGIN
    v_balances := get_customer_wallet_balances(p_customer_id, p_currency);
    RETURN COALESCE((v_balances->>'available_balance')::DECIMAL(20, 2), 0);
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- 6.6. LIEN MANAGEMENT FUNCTIONS
-- =====================================================

-- Function to place a lien on customer wallet
CREATE OR REPLACE FUNCTION place_customer_wallet_lien(
    p_customer_id VARCHAR(255),
    p_amount DECIMAL(20,2),
    p_reason VARCHAR(255),
    p_currency VARCHAR(3) DEFAULT 'NGN',
    p_country VARCHAR(100) DEFAULT 'NG',
    p_description TEXT DEFAULT NULL,
    p_placed_by VARCHAR(255) DEFAULT NULL,
    p_expires_at TIMESTAMPTZ DEFAULT NULL,
    p_consumer_reference VARCHAR(100) DEFAULT NULL
)
RETURNS JSONB AS $$
DECLARE
    v_wallet_id BIGINT;
    v_available_balance DECIMAL(20,2);
    v_lien_reference VARCHAR(100);
    v_lien_id BIGINT;
    v_result JSONB;
BEGIN
    -- Get wallet ID and check available balance
    SELECT wallet_id, (balances->>'available_balance')::DECIMAL(20,2)
    INTO v_wallet_id, v_available_balance
    FROM (
        SELECT (get_customer_wallet_balances(p_customer_id, p_currency)->>'wallet_id')::BIGINT as wallet_id,
               get_customer_wallet_balances(p_customer_id, p_currency) as balances
    ) balance_check;

    IF v_wallet_id IS NULL THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Customer wallet not found',
            'customer_id', p_customer_id,
            'currency', p_currency
        );
    END IF;

    IF v_available_balance < p_amount THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Insufficient available balance for lien',
            'customer_id', p_customer_id,
            'currency', p_currency,
            'requested_amount', p_amount,
            'available_balance', v_available_balance
        );
    END IF;

    -- Generate lien reference
    v_lien_reference := 'LIEN-' || TO_CHAR(CURRENT_TIMESTAMP, 'YYYYMMDDHH24MISS') || '-' || substr(md5(random()::text), 1, 6);

    -- Create lien record
    INSERT INTO customer_wallet_lien (
        customer_id, wallet_id, lien_reference, amount, country, currency,
        status, reason, description, placed_by, placed_at,
        expires_at, consumer_reference
    ) VALUES (
        p_customer_id, v_wallet_id, v_lien_reference, p_amount, p_country, p_currency,
        'active', p_reason, p_description, p_placed_by, CURRENT_TIMESTAMP,
        p_expires_at, p_consumer_reference
    ) RETURNING id INTO v_lien_id;

    -- Build success result
    v_result := jsonb_build_object(
        'success', true,
        'lien_id', v_lien_id,
        'lien_reference', v_lien_reference,
        'customer_id', p_customer_id,
        'wallet_id', v_wallet_id,
        'amount', p_amount,
        'currency', p_currency,
        'reason', p_reason,
        'placed_at', CURRENT_TIMESTAMP,
        'previous_available_balance', v_available_balance,
        'new_available_balance', v_available_balance - p_amount
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to release a customer wallet lien
CREATE OR REPLACE FUNCTION release_customer_wallet_lien(
    p_lien_reference VARCHAR(100),
    p_released_by VARCHAR(255) DEFAULT NULL
)
RETURNS JSONB AS $$
DECLARE
    v_lien_record RECORD;
    v_result JSONB;
BEGIN
    -- Get lien record and validate
    SELECT * INTO v_lien_record
    FROM customer_wallet_lien
    WHERE lien_reference = p_lien_reference;

    IF NOT FOUND THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Lien not found',
            'lien_reference', p_lien_reference
        );
    END IF;

    IF v_lien_record.status != 'active' THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Lien is not active',
            'lien_reference', p_lien_reference,
            'current_status', v_lien_record.status
        );
    END IF;

    -- Release the lien
    UPDATE customer_wallet_lien
    SET status = 'released',
        released_by = p_released_by,
        released_at = CURRENT_TIMESTAMP,
        updated_at = CURRENT_TIMESTAMP
    WHERE lien_reference = p_lien_reference;

    -- Build success result
    v_result := jsonb_build_object(
        'success', true,
        'lien_id', v_lien_record.id,
        'lien_reference', p_lien_reference,
        'customer_id', v_lien_record.customer_id,
        'amount', v_lien_record.amount,
        'currency', v_lien_record.currency,
        'reason', v_lien_record.reason,
        'placed_at', v_lien_record.placed_at,
        'released_at', CURRENT_TIMESTAMP,
        'released_by', p_released_by
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to place a lien on business wallet
CREATE OR REPLACE FUNCTION place_business_wallet_lien(
    p_business_id VARCHAR(255),
    p_amount DECIMAL(20,2),
    p_reason VARCHAR(255),
    p_currency VARCHAR(3) DEFAULT 'NGN',
    p_country VARCHAR(100) DEFAULT 'NG',
    p_description TEXT DEFAULT NULL,
    p_placed_by VARCHAR(255) DEFAULT NULL,
    p_expires_at TIMESTAMPTZ DEFAULT NULL,
    p_consumer_reference VARCHAR(100) DEFAULT NULL
)
RETURNS JSONB AS $$
DECLARE
    v_wallet_id BIGINT;
    v_available_balance DECIMAL(20,2);
    v_lien_reference VARCHAR(100);
    v_lien_id BIGINT;
    v_result JSONB;
BEGIN
    -- Get wallet ID and check available balance
    SELECT wallet_id, (balances->>'available_balance')::DECIMAL(20,2)
    INTO v_wallet_id, v_available_balance
    FROM (
        SELECT (get_business_wallet_balances(p_business_id, p_currency)->>'wallet_id')::BIGINT as wallet_id,
               get_business_wallet_balances(p_business_id, p_currency) as balances
    ) balance_check;

    IF v_wallet_id IS NULL THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Business wallet not found',
            'business_id', p_business_id,
            'currency', p_currency
        );
    END IF;

    IF v_available_balance < p_amount THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Insufficient available balance for lien',
            'business_id', p_business_id,
            'currency', p_currency,
            'requested_amount', p_amount,
            'available_balance', v_available_balance
        );
    END IF;

    -- Generate lien reference
    v_lien_reference := 'BLIEN-' || TO_CHAR(CURRENT_TIMESTAMP, 'YYYYMMDDHH24MISS') || '-' || substr(md5(random()::text), 1, 6);

    -- Create lien record
    INSERT INTO business_wallet_lien (
        business_id, wallet_id, lien_reference, amount, country, currency,
        status, reason, description, placed_by, placed_at,
        expires_at, consumer_reference
    ) VALUES (
        p_business_id, v_wallet_id, v_lien_reference, p_amount, p_country, p_currency,
        'active', p_reason, p_description, p_placed_by, CURRENT_TIMESTAMP,
        p_expires_at, p_consumer_reference
    ) RETURNING id INTO v_lien_id;

    -- Build success result
    v_result := jsonb_build_object(
        'success', true,
        'lien_id', v_lien_id,
        'lien_reference', v_lien_reference,
        'business_id', p_business_id,
        'wallet_id', v_wallet_id,
        'amount', p_amount,
        'currency', p_currency,
        'reason', p_reason,
        'placed_at', CURRENT_TIMESTAMP,
        'previous_available_balance', v_available_balance,
        'new_available_balance', v_available_balance - p_amount
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to release a business wallet lien
CREATE OR REPLACE FUNCTION release_business_wallet_lien(
    p_lien_reference VARCHAR(100),
    p_released_by VARCHAR(255) DEFAULT NULL
)
RETURNS JSONB AS $$
DECLARE
    v_lien_record RECORD;
    v_result JSONB;
BEGIN
    -- Get lien record and validate
    SELECT * INTO v_lien_record
    FROM business_wallet_lien
    WHERE lien_reference = p_lien_reference;

    IF NOT FOUND THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Lien not found',
            'lien_reference', p_lien_reference
        );
    END IF;

    IF v_lien_record.status != 'active' THEN
        RETURN jsonb_build_object(
            'success', false,
            'error', 'Lien is not active',
            'lien_reference', p_lien_reference,
            'current_status', v_lien_record.status
        );
    END IF;

    -- Release the lien
    UPDATE business_wallet_lien
    SET status = 'released',
        released_by = p_released_by,
        released_at = CURRENT_TIMESTAMP,
        updated_at = CURRENT_TIMESTAMP
    WHERE lien_reference = p_lien_reference;

    -- Build success result
    v_result := jsonb_build_object(
        'success', true,
        'lien_id', v_lien_record.id,
        'lien_reference', p_lien_reference,
        'business_id', v_lien_record.business_id,
        'amount', v_lien_record.amount,
        'currency', v_lien_record.currency,
        'reason', v_lien_record.reason,
        'placed_at', v_lien_record.placed_at,
        'released_at', CURRENT_TIMESTAMP,
        'released_by', p_released_by
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to expire old liens automatically
CREATE OR REPLACE FUNCTION expire_old_liens()
RETURNS JSONB AS $$
DECLARE
    v_expired_customer_count INTEGER := 0;
    v_expired_business_count INTEGER := 0;
    v_result JSONB;
BEGIN
    -- Expire customer wallet liens
    UPDATE customer_wallet_lien
    SET status = 'expired',
        updated_at = CURRENT_TIMESTAMP
    WHERE status = 'active'
      AND expires_at IS NOT NULL
      AND expires_at < CURRENT_TIMESTAMP;

    GET DIAGNOSTICS v_expired_customer_count = ROW_COUNT;

    -- Expire business wallet liens
    UPDATE business_wallet_lien
    SET status = 'expired',
        updated_at = CURRENT_TIMESTAMP
    WHERE status = 'active'
      AND expires_at IS NOT NULL
      AND expires_at < CURRENT_TIMESTAMP;

    GET DIAGNOSTICS v_expired_business_count = ROW_COUNT;

    -- Build result
    v_result := jsonb_build_object(
        'success', true,
        'expired_customer_liens', v_expired_customer_count,
        'expired_business_liens', v_expired_business_count,
        'total_expired', v_expired_customer_count + v_expired_business_count,
        'expired_at', CURRENT_TIMESTAMP
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON TABLE customer_wallet_ledger IS 'Sub-ledger tracking all customer wallet transactions with running balance';
COMMENT ON FUNCTION get_customer_balance IS 'Get current balance for a customer wallet';
COMMENT ON FUNCTION get_customer_wallet_balances IS 'Get comprehensive customer wallet balances including liens';
COMMENT ON FUNCTION get_customer_available_balance IS 'Get available balance for withdrawals (total balance minus liens)';
COMMENT ON FUNCTION place_customer_wallet_lien IS 'Place a lien on customer wallet funds for compliance/risk management';
COMMENT ON FUNCTION release_customer_wallet_lien IS 'Release an active customer wallet lien';
COMMENT ON FUNCTION place_business_wallet_lien IS 'Place a lien on business wallet funds for compliance/risk management';
COMMENT ON FUNCTION release_business_wallet_lien IS 'Release an active business wallet lien';
COMMENT ON FUNCTION expire_old_liens IS 'Automatically expire liens that have passed their expiry date';

-- =====================================================
-- 6.5. CUSTOMER ACCOUNTS (CBS)
-- =====================================================

CREATE TABLE customer_account (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE,
    country VARCHAR(100) NOT NULL,
    kyc_data TEXT, -- Encrypted JSONB containing sensitive KYC data (NIN, BVN, TIN, DOB, gender, address, document URLs)
    kyc_metadata JSONB DEFAULT '{}', -- Non-encrypted metadata (provider, verification_status, timestamps, consent)
    kyc_level INTEGER CHECK (kyc_level IN (1, 2, 3)),
    account_number VARCHAR(50) UNIQUE NOT NULL,
    phone_number VARCHAR(50) UNIQUE NOT NULL,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_ca_customer_id ON customer_account(customer_id);
CREATE INDEX idx_ca_email ON customer_account(email);
CREATE INDEX idx_ca_country ON customer_account(country);
CREATE INDEX idx_ca_account_number ON customer_account(account_number);
CREATE INDEX idx_ca_phone_number ON customer_account(phone_number);

-- Trigger function to encrypt NIN and BVN before insert/update
CREATE OR REPLACE FUNCTION encrypt_customer_account_sensitive_fields()
RETURNS TRIGGER AS $$
BEGIN
  -- Encrypt kyc_data if provided
  IF NEW.kyc_data IS NOT NULL AND NEW.kyc_data != '' THEN
    -- Check if already encrypted (hex format, typically >200 chars)
    IF LENGTH(NEW.kyc_data) < 200 THEN
      -- Assume it's plain JSONB, encrypt it
      BEGIN
        NEW.kyc_data := encrypt_jsonb_field(NEW.kyc_data::jsonb);
      EXCEPTION
        WHEN OTHERS THEN
          -- If conversion fails, it might already be encrypted or invalid
          -- Leave as-is to avoid data corruption
      END;
    END IF;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create encryption trigger
CREATE TRIGGER trg_encrypt_customer_account_sensitive_fields
  BEFORE INSERT OR UPDATE ON customer_account
  FOR EACH ROW
  EXECUTE FUNCTION encrypt_customer_account_sensitive_fields();

-- Create read-only view that decrypts kyc_data on SELECT
-- This view is for raw SQL queries only when you need decrypted values
-- USE WITH CAUTION - only for admin/debugging purposes
CREATE OR REPLACE VIEW customer_account_decrypted AS
SELECT
  id,
  customer_id,
  email,
  country,
  decrypt_jsonb_field(kyc_data) AS kyc_data_decrypted,
  kyc_metadata,
  kyc_level,
  account_number,
  phone_number,
  first_name,
  last_name,
  created_at,
  updated_at
FROM customer_account;

-- Triggers
CREATE TRIGGER trg_ca_updated_at
    BEFORE UPDATE ON customer_account
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE customer_account IS 'Customer account information in Core Banking System with encrypted NIN and BVN. Encryption happens automatically via triggers.';
COMMENT ON VIEW customer_account_decrypted IS 'Read-only view for raw SQL queries. Returns decrypted NIN/BVN values. Use this view only when you need to fetch decrypted data via raw queries. All INSERT/UPDATE operations should go through the base table.';
COMMENT ON FUNCTION encrypt_customer_account_sensitive_fields IS 'Encrypts NIN and BVN fields before storage. Triggered automatically on INSERT/UPDATE to customer_account table.';
COMMENT ON FUNCTION get_encryption_key IS 'Retrieves encryption key from application session variable. Set by DatabaseModule on application startup.';

-- =====================================================
-- 6.6. BUSINESS ACCOUNTS (CBS)
-- =====================================================

CREATE TABLE business_account (
    id BIGSERIAL PRIMARY KEY,
    business_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) UNIQUE NOT NULL,
    address VARCHAR(500) NOT NULL,
    country VARCHAR(100) NOT NULL,
    location VARCHAR(255) NOT NULL,
    kyb_data TEXT, -- Encrypted JSONB containing sensitive KYB data (CAC number, TIN, tax certificates, director info, business documents)
    kyb_metadata JSONB DEFAULT '{}', -- Non-encrypted metadata (provider, verification_status, timestamps)
    kyb_level INTEGER CHECK (kyb_level IN (1, 2, 3)),
    account_number VARCHAR(50) UNIQUE NOT NULL,
    phone_number VARCHAR(50) UNIQUE NOT NULL,
    category VARCHAR(64),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_ba_business_id ON business_account(business_id);
CREATE INDEX idx_ba_email ON business_account(email);
CREATE INDEX idx_ba_name ON business_account(name);
CREATE INDEX idx_ba_country ON business_account(country);
CREATE INDEX idx_ba_account_number ON business_account(account_number);
CREATE INDEX idx_ba_phone_number ON business_account(phone_number);
CREATE INDEX idx_ba_status ON business_account(status);
CREATE INDEX idx_ba_category ON business_account(category);

-- Trigger function to encrypt registration_number and tax_id before insert/update
CREATE OR REPLACE FUNCTION encrypt_business_account_sensitive_fields()
RETURNS TRIGGER AS $$
BEGIN
  -- Encrypt kyb_data if provided
  IF NEW.kyb_data IS NOT NULL AND NEW.kyb_data != '' THEN
    -- Check if already encrypted (hex format, typically >200 chars)
    IF LENGTH(NEW.kyb_data) < 200 THEN
      -- Assume it's plain JSONB, encrypt it
      BEGIN
        NEW.kyb_data := encrypt_jsonb_field(NEW.kyb_data::jsonb);
      EXCEPTION
        WHEN OTHERS THEN
          -- If conversion fails, it might already be encrypted or invalid
          -- Leave as-is to avoid data corruption
      END;
    END IF;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create encryption trigger
CREATE TRIGGER trg_encrypt_business_account_sensitive_fields
  BEFORE INSERT OR UPDATE ON business_account
  FOR EACH ROW
  EXECUTE FUNCTION encrypt_business_account_sensitive_fields();

-- Create read-only view that decrypts kyb_data on SELECT
-- This view is for raw SQL queries only when you need decrypted values
-- USE WITH CAUTION - only for admin/debugging purposes
CREATE OR REPLACE VIEW business_account_decrypted AS
SELECT
  id,
  business_id,
  email,
  name,
  address,
  country,
  location,
  decrypt_jsonb_field(kyb_data) AS kyb_data_decrypted,
  kyb_metadata,
  kyb_level,
  account_number,
  phone_number,
  category,
  status,
  created_at,
  updated_at
FROM business_account;

-- Triggers
CREATE TRIGGER trg_ba_updated_at
    BEFORE UPDATE ON business_account
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE business_account IS 'Business account information in Core Banking System with encrypted registration_number and tax_id. Encryption happens automatically via triggers.';
COMMENT ON VIEW business_account_decrypted IS 'Read-only view for raw SQL queries. Returns decrypted registration_number and tax_id values. Use this view only when you need to fetch decrypted data via raw queries. All INSERT/UPDATE operations should go through the base table.';
COMMENT ON FUNCTION encrypt_business_account_sensitive_fields IS 'Encrypts registration_number and tax_id fields before storage. Triggered automatically on INSERT/UPDATE to business_account table.';

-- =====================================================
-- 7. BUSINESS WALLETS
-- =====================================================

CREATE TABLE business_wallet (
    id BIGSERIAL PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'frozen', 'closed')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uq_bw_business_currency UNIQUE (business_id, currency)
);

-- Indexes
CREATE INDEX idx_bw_business_id ON business_wallet(business_id);
CREATE INDEX idx_bw_currency ON business_wallet(currency);
CREATE INDEX idx_bw_status ON business_wallet(status);

-- Triggers
CREATE TRIGGER trg_bw_updated_at
    BEFORE UPDATE ON business_wallet
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE business_wallet IS 'Business wallets - one per currency per business';

-- =====================================================
-- 7.5. BUSINESS WALLET LEDGER
-- =====================================================

CREATE TABLE business_wallet_ledger (
    id BIGSERIAL PRIMARY KEY,
    business_wallet_id BIGINT NOT NULL,
    business_id VARCHAR(255) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    transaction_date TIMESTAMPTZ DEFAULT NOW(),
    transaction_type VARCHAR(50) NOT NULL,
    debit_amount DECIMAL(20,2) DEFAULT 0,
    credit_amount DECIMAL(20,2) DEFAULT 0,
    balance_before DECIMAL(20,2) NOT NULL,
    balance_after DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    exchange_rate DECIMAL(20,8),
    journal_entry_id BIGINT NOT NULL,
    journal_entry_line_id BIGINT NOT NULL,
    reference VARCHAR(100) NOT NULL,
    narration TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_bwl_wallet FOREIGN KEY (business_wallet_id) REFERENCES business_wallet(id),
    CONSTRAINT fk_bwl_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_bwl_journal_entry_line FOREIGN KEY (journal_entry_line_id) REFERENCES journal_entry_line(id),
    CONSTRAINT chk_bwl_one_side_only CHECK (
        (debit_amount > 0 AND credit_amount = 0) OR
        (credit_amount > 0 AND debit_amount = 0)
    ),
    -- Standard banking convention for liability sub-ledgers: credit increases the
    -- balance (funds in), debit decreases it (funds out). Mirrors the GL direction
    -- on the credit-normal control account 2.01.002.
    CONSTRAINT chk_bwl_balance_calculation CHECK (
        balance_after = balance_before + credit_amount - debit_amount
    ),
    CONSTRAINT chk_bwl_non_negative_balance CHECK (balance_after >= 0)
);

-- Indexes
CREATE INDEX idx_bwl_wallet_id ON business_wallet_ledger(business_wallet_id);
CREATE INDEX idx_bwl_business_id ON business_wallet_ledger(business_id);
CREATE INDEX idx_bwl_currency ON business_wallet_ledger(currency);
CREATE INDEX idx_bwl_business_currency ON business_wallet_ledger(business_id, currency);
CREATE INDEX idx_bwl_transaction_date ON business_wallet_ledger(transaction_date);
CREATE INDEX idx_bwl_country ON business_wallet_ledger(country);
CREATE INDEX idx_bwl_latest_balance ON business_wallet_ledger(business_wallet_id, id DESC);

-- Function to get current business balance (returns available balance by default)
CREATE OR REPLACE FUNCTION get_business_balance(p_business_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS DECIMAL(20, 2) AS $$
BEGIN
    RETURN get_business_available_balance(p_business_id, p_currency);
END;
$$ LANGUAGE plpgsql;

-- Function to get business wallet balances including liens and ledger context
CREATE OR REPLACE FUNCTION get_business_wallet_balances(p_business_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS JSONB AS $$
DECLARE
    v_total_balance DECIMAL(20, 2) := 0;
    v_total_liens DECIMAL(20, 2) := 0;
    v_available_balance DECIMAL(20, 2) := 0;
    v_wallet_id BIGINT;
    v_last_reference VARCHAR(100);
    v_last_transaction_at TIMESTAMPTZ;
    v_last_journal_entry_id BIGINT;
    v_last_posted_at TIMESTAMPTZ;
    v_result JSONB;
BEGIN
    -- Get wallet ID and current balance
    SELECT
        bw.id,
        COALESCE(bwl.balance_after, 0),
        bwl.reference,
        bwl.transaction_date,
        bwl.journal_entry_id,
        bwl.created_at
    INTO
        v_wallet_id,
        v_total_balance,
        v_last_reference,
        v_last_transaction_at,
        v_last_journal_entry_id,
        v_last_posted_at
    FROM business_wallet bw
    LEFT JOIN LATERAL (
        SELECT reference,
               transaction_date,
               journal_entry_id,
               created_at,
               balance_after
        FROM business_wallet_ledger
        WHERE business_wallet_id = bw.id
        ORDER BY id DESC
        LIMIT 1
    ) bwl ON TRUE
    WHERE bw.business_id = p_business_id
      AND bw.currency = p_currency;

    -- Get total active liens for this wallet
    SELECT COALESCE(SUM(amount), 0)
    INTO v_total_liens
    FROM business_wallet_lien
    WHERE business_id = p_business_id
      AND wallet_id = v_wallet_id
      AND status = 'active'
      AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP);

    -- Calculate available balance
    v_available_balance := GREATEST(v_total_balance - v_total_liens, 0);

    -- Build result
    v_result := jsonb_build_object(
        'business_id', p_business_id,
        'currency', p_currency,
        'wallet_id', v_wallet_id,
        'total_balance', v_total_balance,
        'total_liens', v_total_liens,
        'available_balance', v_available_balance,
        'pending_liens', 0,
        'unsettled_balance', 0,
        'has_liens', v_total_liens > 0,
        'last_transaction_reference', v_last_reference,
        'last_transaction_at', v_last_transaction_at,
        'last_journal_entry_id', v_last_journal_entry_id,
        'last_posted_at', v_last_posted_at
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Function to get available business balance (what can be withdrawn)
CREATE OR REPLACE FUNCTION get_business_available_balance(p_business_id VARCHAR(255), p_currency VARCHAR(3) DEFAULT 'NGN')
RETURNS DECIMAL(20, 2) AS $$
DECLARE
    v_balances JSONB;
BEGIN
    v_balances := get_business_wallet_balances(p_business_id, p_currency);
    RETURN COALESCE((v_balances->>'available_balance')::DECIMAL(20, 2), 0);
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON TABLE business_wallet_ledger IS 'Sub-ledger tracking all business wallet transactions with withdrawal details';
COMMENT ON FUNCTION get_business_balance IS 'Get current balance for a business wallet by currency';

-- =====================================================
-- 8. TRANSACTION LEDGER
-- =====================================================

CREATE TABLE transaction (
    id BIGSERIAL PRIMARY KEY,
    reference VARCHAR(255) UNIQUE NOT NULL,
    consumer_reference VARCHAR(255),
    provider_reference VARCHAR(255),
    provider VARCHAR(50),
    channel VARCHAR(50),
    token_id VARCHAR(255),
    sender_id VARCHAR(255) NOT NULL,
    sender_type VARCHAR(50) NOT NULL,
    recipient_id VARCHAR(255),
    recipient_type VARCHAR(50),
    transaction_type VARCHAR(50) NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    sender_fee_amount DECIMAL(20,2) DEFAULT 0,
    recipient_fee_amount DECIMAL(20,2) DEFAULT 0,
    total_amount DECIMAL(20,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    country VARCHAR(100) NOT NULL,
    exchange_rate DECIMAL(20,8),
    status VARCHAR(50) NOT NULL,
    initiated_at TIMESTAMPTZ DEFAULT NOW(),
    confirmed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    is_internal BOOLEAN DEFAULT FALSE,
    is_geopay BOOLEAN DEFAULT FALSE,
    geopay_location JSONB,
    recipient_account_number VARCHAR(20),
    recipient_account_name VARCHAR(100),
    recipient_bank_code VARCHAR(10),
    sponsor_instruction_id BIGINT,
    journal_entry_id BIGINT,
    anchor_reference VARCHAR(255),
    narration TEXT,
    failure_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_tl_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_tl_anchor_reference FOREIGN KEY (anchor_reference) REFERENCES transaction(reference),

    -- Constraints
    CONSTRAINT chk_tl_total_amount CHECK (total_amount = amount + sender_fee_amount),
    CONSTRAINT chk_tl_positive_amounts CHECK (amount > 0 AND sender_fee_amount >= 0 AND recipient_fee_amount >= 0 AND total_amount > 0)
);

-- Indexes
CREATE INDEX idx_tl_reference ON transaction(reference);
CREATE INDEX idx_tl_token_id ON transaction(token_id);
CREATE INDEX idx_tl_sender_id ON transaction(sender_id);
CREATE INDEX idx_tl_recipient_id ON transaction(recipient_id);
CREATE INDEX idx_tl_status ON transaction(status);
CREATE INDEX idx_tl_is_geopay ON transaction(is_geopay);
CREATE INDEX idx_tl_geopay_location_gin ON transaction USING GIN(geopay_location);
CREATE INDEX idx_tl_initiated_at ON transaction(initiated_at);
CREATE INDEX idx_tl_completed_at ON transaction(completed_at);
CREATE INDEX idx_tl_country ON transaction(country);
CREATE INDEX idx_tl_metadata_gin ON transaction USING GIN(metadata);
CREATE INDEX idx_tl_provider ON transaction(provider) WHERE provider IS NOT NULL;
CREATE INDEX idx_tl_channel ON transaction(channel) WHERE channel IS NOT NULL;
CREATE INDEX idx_tl_provider_reference ON transaction(provider_reference) WHERE provider_reference IS NOT NULL;
CREATE INDEX idx_tl_consumer_reference ON transaction(consumer_reference) WHERE consumer_reference IS NOT NULL;
CREATE INDEX idx_tl_anchor_reference ON transaction(anchor_reference) WHERE anchor_reference IS NOT NULL;

-- Triggers
CREATE TRIGGER trg_tl_updated_at
    BEFORE UPDATE ON transaction
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE transaction IS 'Complete audit trail of all transactions end-to-end';

-- =====================================================
-- 9. FEE LEDGER
-- =====================================================

CREATE TABLE fee_ledger (
    id BIGSERIAL PRIMARY KEY,
    reference VARCHAR(255),
    customer_id VARCHAR(255),
    business_id VARCHAR(255),
    fee_type VARCHAR(50) NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    country VARCHAR(100) NOT NULL,
    exchange_rate DECIMAL(20,8),
    revenue_account_code VARCHAR(20),
    expense_account_code VARCHAR(20),
    journal_entry_id BIGINT NOT NULL,
    collection_method VARCHAR(50),
    -- collection_status enum:
    --   'pending'   - posted, awaiting collection (e.g. wallet_debit not yet settled)
    --   'collected' - fee was successfully realized to revenue
    --   'waived'    - operator/promotion waiver (no money moved)
    --   'refunded'  - customer goodwill / dispute refund (separate accounting decision)
    --   'reversed'  - the originating transaction was reversed; this row is the
    --                 mechanical claw-back of fee revenue tied to a journal reversal
    collection_status VARCHAR(20) DEFAULT 'collected' CHECK (collection_status IN ('pending', 'collected', 'waived', 'refunded', 'reversed')),
    -- When this row is the fee leg of a journal reversal, point at the original fee_ledger row.
    -- Mirrors the journal_entry.reversed_entry_id naming convention.
    reversed_fee_id BIGINT,
    fee_date DATE NOT NULL,
    collected_at TIMESTAMPTZ,
    description TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_fl_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_fl_revenue_account FOREIGN KEY (revenue_account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT fk_fl_expense_account FOREIGN KEY (expense_account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT fk_fl_reversed_fee FOREIGN KEY (reversed_fee_id) REFERENCES fee_ledger(id),

    -- Constraints
    CONSTRAINT chk_fl_positive_amount CHECK (amount > 0),
    CONSTRAINT chk_fl_account_code CHECK (
        (revenue_account_code IS NOT NULL AND expense_account_code IS NULL) OR
        (revenue_account_code IS NULL AND expense_account_code IS NOT NULL)
    ),
    -- A 'reversed' row must point at its original; a non-'reversed' row must not.
    CONSTRAINT chk_fl_reversed_link CHECK (
        (collection_status = 'reversed' AND reversed_fee_id IS NOT NULL)
        OR (collection_status <> 'reversed' AND reversed_fee_id IS NULL)
    )
);

-- Indexes
CREATE INDEX idx_fl_reference ON fee_ledger(reference) WHERE reference IS NOT NULL;
CREATE INDEX idx_fl_customer_id ON fee_ledger(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_fl_business_id ON fee_ledger(business_id) WHERE business_id IS NOT NULL;
CREATE INDEX idx_fl_fee_type ON fee_ledger(fee_type);
CREATE INDEX idx_fl_country ON fee_ledger(country);
CREATE INDEX idx_fl_fee_date ON fee_ledger(fee_date);
CREATE INDEX idx_fl_created_at ON fee_ledger(created_at);
CREATE INDEX idx_fl_reversed_fee_id ON fee_ledger(reversed_fee_id) WHERE reversed_fee_id IS NOT NULL;

-- Comments
COMMENT ON TABLE fee_ledger IS 'Track all fees collected, expenses incurred, and reversals (status = ''reversed'' linked via reversed_fee_id).';
COMMENT ON COLUMN fee_ledger.reversed_fee_id IS 'When this row is the fee leg of a journal reversal, points at the original fee_ledger row.';

-- =====================================================
-- 12. SPONSOR BANK INFRASTRUCTURE
-- =====================================================

CREATE TABLE sponsor (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    swift_code VARCHAR(11),
    country VARCHAR(100) NOT NULL,
    contact_person VARCHAR(100),
    contact_email VARCHAR(100),
    contact_phone VARCHAR(20),
    api_base_url TEXT NOT NULL,
    credentials_ref VARCHAR(200),
    capabilities JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_sb_country ON sponsor(country);
CREATE INDEX idx_sb_is_active ON sponsor(is_active) WHERE is_active = TRUE;

CREATE TABLE sponsor_nostro_account (
    id BIGSERIAL PRIMARY KEY,
    sponsor_id BIGINT NOT NULL,
    sponsor_account_code VARCHAR(50) UNIQUE NOT NULL,
    account_number VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    current_balance DECIMAL(20,2) DEFAULT 0,
    available_balance DECIMAL(20,2) DEFAULT 0,
    last_statement_date DATE,
    reconciliation_status VARCHAR(20) DEFAULT 'pending',
    last_reconciled_at TIMESTAMPTZ,
    is_primary BOOLEAN DEFAULT FALSE,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_sna_sponsor FOREIGN KEY (sponsor_id) REFERENCES sponsor(id),
    CONSTRAINT uq_sna_bank_account UNIQUE (sponsor_id, account_number)
);

-- Indexes
CREATE INDEX idx_sna_sponsor_id ON sponsor_nostro_account(sponsor_id);
CREATE INDEX idx_sna_sponsor_account_code ON sponsor_nostro_account(sponsor_account_code);
CREATE INDEX idx_sna_currency ON sponsor_nostro_account(currency);
CREATE INDEX idx_sna_reconciliation_status ON sponsor_nostro_account(reconciliation_status);
CREATE INDEX idx_sna_is_primary ON sponsor_nostro_account(is_primary);
CREATE INDEX idx_sna_is_active ON sponsor_nostro_account(is_active);

-- Triggers
CREATE TRIGGER trg_sna_updated_at
    BEFORE UPDATE ON sponsor_nostro_account
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE sponsor_nostro_account IS 'Promeys accounts held at sponsor banks - one per currency per bank';
COMMENT ON COLUMN sponsor_nostro_account.sponsor_account_code IS 'Promeys internal identifier for this nostro account (e.g., NOSTRO_NGN_001)';
COMMENT ON COLUMN sponsor_nostro_account.account_number IS 'Actual bank account number at sponsor bank';
COMMENT ON COLUMN sponsor_nostro_account.is_primary IS 'Primary/default nostro account for this sponsor bank';
COMMENT ON COLUMN sponsor_nostro_account.reconciliation_status IS 'Status of reconciliation with bank statement (pending, matched, unmatched)';

CREATE TABLE sponsor_instruction (
    id BIGSERIAL PRIMARY KEY,
    instruction_id VARCHAR(255) UNIQUE NOT NULL,
    instruction_reference VARCHAR(100) UNIQUE NOT NULL,
    reference VARCHAR(255) NOT NULL,
    token_id VARCHAR(255),
    instruction_type VARCHAR(50) NOT NULL,
    sponsor_id BIGINT NOT NULL,
    sponsor_nostro_account_id BIGINT,
    channel VARCHAR(50) DEFAULT 'bank',
    scheme VARCHAR(50),
    amount DECIMAL(20,2),
    currency VARCHAR(3) DEFAULT 'NGN',
    beneficiary_account_number VARCHAR(20) NOT NULL,
    beneficiary_account_name VARCHAR(100),
    beneficiary_bank_code VARCHAR(10) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    attempts INTEGER DEFAULT 0,
    max_attempts INTEGER DEFAULT 3,
    last_attempt_at TIMESTAMPTZ,
    next_retry_at TIMESTAMPTZ,
    sponsor_reference VARCHAR(100),
    nibss_session_id VARCHAR(100),
    response_code VARCHAR(50),
    response_message TEXT,
    sent_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    error_message TEXT,
    error_details JSONB,
    nibss_fee DECIMAL(20,2) DEFAULT 0,
    sponsor_fee DECIMAL(20,2) DEFAULT 0,
    journal_entry_id BIGINT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_si_sponsor FOREIGN KEY (sponsor_id) REFERENCES sponsor(id),
    CONSTRAINT fk_si_nostro_account FOREIGN KEY (sponsor_nostro_account_id) REFERENCES sponsor_nostro_account(id),
    CONSTRAINT fk_si_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id)
);

-- Indexes
CREATE INDEX idx_si_instruction_id ON sponsor_instruction(instruction_id);
CREATE INDEX idx_si_instruction_reference ON sponsor_instruction(instruction_reference);
CREATE INDEX idx_si_reference ON sponsor_instruction(reference);
CREATE INDEX idx_si_sponsor_id ON sponsor_instruction(sponsor_id);
CREATE INDEX idx_si_sponsor_nostro_account_id ON sponsor_instruction(sponsor_nostro_account_id);
CREATE INDEX idx_si_status ON sponsor_instruction(status);
CREATE INDEX idx_si_next_retry_at ON sponsor_instruction(next_retry_at);
CREATE INDEX idx_si_sponsor_reference ON sponsor_instruction(sponsor_reference);
CREATE INDEX idx_si_nibss_session_id ON sponsor_instruction(nibss_session_id);
CREATE INDEX idx_si_completed_at ON sponsor_instruction(completed_at);
CREATE INDEX idx_si_journal_entry_id ON sponsor_instruction(journal_entry_id);

-- Triggers
CREATE TRIGGER trg_si_updated_at
    BEFORE UPDATE ON sponsor_instruction
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE sponsor IS 'Master table for sponsor banks';
COMMENT ON TABLE sponsor_nostro_account IS 'Promeys accounts held at sponsor banks';
COMMENT ON TABLE sponsor_instruction IS 'Instructions sent to sponsor banks for withdrawals';

-- =====================================================
-- 13. SHADOW LEDGERS FOR RECONCILIATION
-- =====================================================

CREATE TABLE shadow_nostro_ledger (
    id BIGSERIAL PRIMARY KEY,
    sponsor_nostro_account_id BIGINT NOT NULL,
    sponsor_account_code VARCHAR(50) NOT NULL,
    transaction_date DATE NOT NULL,
    value_date TIMESTAMPTZ NOT NULL,
    description TEXT NOT NULL,
    debit_amount DECIMAL(20,2) DEFAULT 0,
    credit_amount DECIMAL(20,2) DEFAULT 0,
    balance DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    bank_reference VARCHAR(100),
    nostro_reference VARCHAR(100),
    reconciliation_status VARCHAR(20) DEFAULT 'unmatched',
    matched_journal_entry_id BIGINT,
    matched_sponsor_instruction_id BIGINT,
    reconciliation_notes TEXT,
    bank_statement_data JSONB,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_snl_nostro_account FOREIGN KEY (sponsor_nostro_account_id) REFERENCES sponsor_nostro_account(id),
    CONSTRAINT fk_snl_journal_entry FOREIGN KEY (matched_journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_snl_sponsor_instruction FOREIGN KEY (matched_sponsor_instruction_id) REFERENCES sponsor_instruction(id)
);

CREATE INDEX idx_snl_sponsor_nostro_account_id ON shadow_nostro_ledger(sponsor_nostro_account_id);
CREATE INDEX idx_snl_sponsor_account_code ON shadow_nostro_ledger(sponsor_account_code);
CREATE INDEX idx_snl_transaction_date ON shadow_nostro_ledger(transaction_date);
CREATE INDEX idx_snl_value_date ON shadow_nostro_ledger(value_date);
CREATE INDEX idx_snl_country ON shadow_nostro_ledger(country);
CREATE INDEX idx_snl_currency ON shadow_nostro_ledger(currency);
CREATE INDEX idx_snl_bank_reference ON shadow_nostro_ledger(bank_reference);
CREATE INDEX idx_snl_nostro_reference ON shadow_nostro_ledger(nostro_reference);
CREATE INDEX idx_snl_reconciliation_status ON shadow_nostro_ledger(reconciliation_status);
CREATE INDEX idx_snl_matched_journal_entry_id ON shadow_nostro_ledger(matched_journal_entry_id);
CREATE INDEX idx_snl_matched_instruction_id ON shadow_nostro_ledger(matched_sponsor_instruction_id);

CREATE TRIGGER trg_snl_updated_at
    BEFORE UPDATE ON shadow_nostro_ledger
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE shadow_nostro_ledger IS 'Mirror of sponsor bank statements for reconciliation';

-- =====================================================
-- 14. RECONCILIATION FRAMEWORK
-- =====================================================

CREATE TABLE reconciliation_record (
    id BIGSERIAL PRIMARY KEY,
    reconciliation_id VARCHAR(100) UNIQUE NOT NULL,
    reconciliation_type VARCHAR(50) NOT NULL DEFAULT 'sponsor_bank',
    reconciliation_date DATE NOT NULL DEFAULT CURRENT_DATE,
    sponsor_id BIGINT,
    nostro_account_id BIGINT,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    account_code VARCHAR(50),
    opening_balance DECIMAL(20,2) DEFAULT 0,
    closing_balance DECIMAL(20,2) DEFAULT 0,
    statement_balance DECIMAL(20,2) DEFAULT 0,
    total_items INTEGER DEFAULT 0,
    matched_items INTEGER DEFAULT 0,
    unmatched_items INTEGER DEFAULT 0,
    exception_items INTEGER DEFAULT 0,
    notes TEXT,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    control_account_balance DECIMAL(20,2),
    sub_ledger_balance DECIMAL(20,2),
    external_balance DECIMAL(20,2),
    difference DECIMAL(20,2) DEFAULT 0,
    difference_percentage DECIMAL(10,4),
    status VARCHAR(50) DEFAULT 'pending',
    resolution_notes TEXT,
    resolved_by VARCHAR(100),
    resolved_at TIMESTAMPTZ,
    unmatched_items_count INTEGER DEFAULT 0,
    unmatched_items_amount DECIMAL(20,2) DEFAULT 0,
    approved_by VARCHAR(100),
    approved_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    completed_by VARCHAR(100),
    metadata JSONB,
    created_by VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_rr_sponsor FOREIGN KEY (sponsor_id) REFERENCES sponsor(id),
    CONSTRAINT fk_rr_nostro_account FOREIGN KEY (nostro_account_id) REFERENCES sponsor_nostro_account(id),
    CONSTRAINT fk_rr_account_code FOREIGN KEY (account_code) REFERENCES chart_of_account(account_code),
    CONSTRAINT chk_rr_period CHECK (period_end >= period_start)
);

CREATE TABLE reconciliation_item (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL,
    source VARCHAR(50) NOT NULL,
    transaction_date TIMESTAMPTZ NOT NULL,
    value_date TIMESTAMPTZ,
    reference VARCHAR(255) NOT NULL,
    description TEXT,
    debit_amount DECIMAL(20,2) NOT NULL DEFAULT 0,
    credit_amount DECIMAL(20,2) NOT NULL DEFAULT 0,
    running_balance DECIMAL(20,2),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    matched_item_id BIGINT,
    match_confidence DOUBLE PRECISION,
    exception_reason TEXT,
    internal_reference VARCHAR(100),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_ri_session FOREIGN KEY (session_id) REFERENCES reconciliation_record(id) ON DELETE CASCADE,
    CONSTRAINT fk_ri_matched_item FOREIGN KEY (matched_item_id) REFERENCES reconciliation_item(id) ON DELETE SET NULL,
    CONSTRAINT chk_ri_source CHECK (source IN ('internal', 'external')),
    CONSTRAINT chk_ri_status CHECK (status IN ('pending', 'matched', 'exception'))
);

CREATE TABLE reconciliation_exception_item (
    id BIGSERIAL PRIMARY KEY,
    reconciliation_record_id BIGINT NOT NULL,
    exception_type VARCHAR(50) NOT NULL,
    reference VARCHAR(100),
    description TEXT,
    amount DECIMAL(20,2),
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    gl_entry_id BIGINT,
    subledger_entry_id VARCHAR(100),
    consumer_reference VARCHAR(100),
    exception_date DATE NOT NULL,
    age_days INTEGER,
    status VARCHAR(50) DEFAULT 'open',
    resolution_action VARCHAR(100),
    resolution_notes TEXT,
    resolved_by VARCHAR(100),
    resolved_at TIMESTAMPTZ,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_rei_reconciliation_record FOREIGN KEY (reconciliation_record_id) REFERENCES reconciliation_record(id) ON DELETE CASCADE,
    CONSTRAINT fk_rei_gl_entry FOREIGN KEY (gl_entry_id) REFERENCES journal_entry(id)
);

-- Indexes
CREATE INDEX idx_rr_reconciliation_id ON reconciliation_record(reconciliation_id);
CREATE INDEX idx_rr_reconciliation_type ON reconciliation_record(reconciliation_type);
CREATE INDEX idx_rr_reconciliation_date ON reconciliation_record(reconciliation_date);
CREATE INDEX idx_rr_sponsor_id ON reconciliation_record(sponsor_id);
CREATE INDEX idx_rr_nostro_account_id ON reconciliation_record(nostro_account_id);
CREATE INDEX idx_rr_account_code ON reconciliation_record(account_code);
CREATE INDEX idx_rr_country ON reconciliation_record(country);
CREATE INDEX idx_rr_currency ON reconciliation_record(currency);
CREATE INDEX idx_rr_status ON reconciliation_record(status);
CREATE INDEX idx_ri_session_id ON reconciliation_item(session_id);
CREATE INDEX idx_ri_source ON reconciliation_item(source);
CREATE INDEX idx_ri_status ON reconciliation_item(status);
CREATE INDEX idx_ri_transaction_date ON reconciliation_item(transaction_date);
CREATE INDEX idx_ri_reference ON reconciliation_item(reference);
CREATE INDEX idx_ri_matched_item_id ON reconciliation_item(matched_item_id);
CREATE INDEX idx_rei_record_id ON reconciliation_exception_item(reconciliation_record_id);
CREATE INDEX idx_rei_exception_type ON reconciliation_exception_item(exception_type);
CREATE INDEX idx_rei_reference ON reconciliation_exception_item(reference);
CREATE INDEX idx_rei_country ON reconciliation_exception_item(country);
CREATE INDEX idx_rei_currency ON reconciliation_exception_item(currency);
CREATE INDEX idx_rei_gl_entry_id ON reconciliation_exception_item(gl_entry_id);
CREATE INDEX idx_rei_status ON reconciliation_exception_item(status);

-- Triggers
CREATE TRIGGER trg_rr_updated_at
    BEFORE UPDATE ON reconciliation_record
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_ri_updated_at
    BEFORE UPDATE ON reconciliation_item
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE reconciliation_record IS 'Track reconciliation processes';
COMMENT ON TABLE reconciliation_item IS 'Individual reconciliation items from internal and external sources';
COMMENT ON TABLE reconciliation_exception_item IS 'Individual reconciliation exceptions';

-- =====================================================
-- 16. TRANSACTION STATE HISTORY
-- =====================================================

CREATE TABLE transaction_history (
    id BIGSERIAL PRIMARY KEY,
    reference VARCHAR(255) NOT NULL,
    from_state VARCHAR(50),
    to_state VARCHAR(50) NOT NULL,
    transition_at TIMESTAMPTZ DEFAULT NOW(),
    reason TEXT,
    metadata JSONB,
    changed_by VARCHAR(100),
    journal_entry_id BIGINT,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_tsh_transaction FOREIGN KEY (reference) REFERENCES transaction(reference),
    CONSTRAINT fk_tsh_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id)
);

-- Indexes
CREATE INDEX idx_tsh_reference ON transaction_history(reference);
CREATE INDEX idx_tsh_to_state ON transaction_history(to_state);
CREATE INDEX idx_tsh_transition_at ON transaction_history(transition_at);
CREATE INDEX idx_tsh_changed_by ON transaction_history(changed_by);

-- Comments
COMMENT ON TABLE transaction_history IS 'Track all state changes for transactions';

-- Trigger function to automatically track transaction state changes (UPDATE)
CREATE OR REPLACE FUNCTION track_transaction_state_change()
RETURNS TRIGGER AS $$
DECLARE
    v_journal_entry_id BIGINT;
    v_changed_by VARCHAR(100);
    v_reason TEXT;
    v_metadata JSONB;
BEGIN
    -- Only track if status actually changed
    IF OLD.status IS DISTINCT FROM NEW.status THEN
        v_journal_entry_id := NEW.journal_entry_id;

        -- Extract changed_by from metadata, or default to 'system'
        v_changed_by := COALESCE(
            NEW.metadata->>'changed_by',
            NEW.metadata->>'posted_by',
            'system'
        );

        -- Build reason based on status change and available context
        v_reason := CASE
            WHEN NEW.status = 'failed' AND NEW.failure_reason IS NOT NULL THEN
                NEW.failure_reason
            WHEN NEW.status = 'completed' AND NEW.completed_at IS NOT NULL THEN
                'Transaction completed successfully'
            WHEN NEW.status = 'pending_confirmation' THEN
                'Transaction initiated, awaiting confirmation'
            WHEN NEW.status = 'expired' THEN
                'Transaction expired due to timeout'
            ELSE
                'State transition: ' || COALESCE(OLD.status, 'NULL') || ' -> ' || NEW.status
        END;

        -- Build metadata with context about the transition
        v_metadata := jsonb_build_object(
            'from_status', OLD.status,
            'to_status', NEW.status,
            'transaction_type', NEW.transaction_type,
            'initiated_at', NEW.initiated_at,
            'confirmed_at', NEW.confirmed_at,
            'completed_at', NEW.completed_at,
            'failed_at', NEW.failed_at,
            'expired_at', NEW.expired_at
        );

        -- Insert state history record
        INSERT INTO transaction_history (
            reference,
            from_state,
            to_state,
            transition_at,
            reason,
            metadata,
            changed_by,
            journal_entry_id
        ) VALUES (
            NEW.reference,
            OLD.status,
            NEW.status,
            NOW(),
            v_reason,
            v_metadata,
            v_changed_by,
            v_journal_entry_id
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger function to track initial transaction state (INSERT)
CREATE OR REPLACE FUNCTION track_transaction_initial_state()
RETURNS TRIGGER AS $$
DECLARE
    v_changed_by VARCHAR(100);
    v_reason TEXT;
    v_metadata JSONB;
BEGIN
    -- Extract changed_by from metadata, or default to 'system'
    v_changed_by := COALESCE(
        NEW.metadata->>'changed_by',
        NEW.metadata->>'posted_by',
        'system'
    );

    -- Build reason for initial state
    v_reason := CASE
        WHEN NEW.status = 'pending_confirmation' THEN
            'Transaction created, awaiting confirmation'
        WHEN NEW.status = 'completed' THEN
            'Transaction created and completed'
        ELSE
            'Transaction created with status: ' || NEW.status
    END;

    -- Build metadata with transaction context
    v_metadata := jsonb_build_object(
        'to_status', NEW.status,
        'transaction_type', NEW.transaction_type,
        'initiated_at', NEW.initiated_at,
        'is_initial_state', true
    );

    -- Insert initial state history record
    INSERT INTO transaction_history (
        reference,
        from_state,
        to_state,
        transition_at,
        reason,
        metadata,
        changed_by,
        journal_entry_id
    ) VALUES (
        NEW.reference,
        NULL, -- No previous state for initial creation
        NEW.status,
        COALESCE(NEW.initiated_at, NOW()),
        v_reason,
        v_metadata,
        v_changed_by,
        NULL -- No journal entry yet for initial state
    );

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to track state changes on UPDATE
CREATE TRIGGER trg_track_transaction_state_change
    AFTER UPDATE ON transaction
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION track_transaction_state_change();

-- Create trigger to track initial state on INSERT
CREATE TRIGGER trg_track_transaction_initial_state
    AFTER INSERT ON transaction
    FOR EACH ROW
    EXECUTE FUNCTION track_transaction_initial_state();

-- Comments
COMMENT ON FUNCTION track_transaction_state_change IS 'Automatically tracks all transaction status changes in transaction_history';
COMMENT ON FUNCTION track_transaction_initial_state IS 'Automatically tracks initial transaction state when transaction is created';

-- =====================================================
-- 17. CORE POSTING ENGINE FUNCTIONS
-- =====================================================

-- Master posting function
CREATE OR REPLACE FUNCTION post_journal_entry(
    p_reference VARCHAR(100),
    p_transaction_type VARCHAR(50),
    p_narration TEXT,
    p_entry_lines JSONB,
    p_posted_by VARCHAR(255),
    p_metadata JSONB DEFAULT NULL,
    p_posting_rule_id BIGINT DEFAULT NULL,
    p_posting_rule_version INTEGER DEFAULT NULL,
    -- Reversal context (Phase 5). When p_is_reversal = TRUE the function:
    --   - Stamps the journal_entry with is_reversal/reversed_entry_id/reversal_reason
    --     (chk_je_reversal_link enforces consistency).
    --   - Treats every fee-targeted line as a fee reversal (even without per-line
    --     is_fee_reversal=true), so fee_ledger writes a 'reversed' row linked to the
    --     original via reversed_fee_id, looked up by p_reversed_entry_id +
    --     revenue_account_code.
    p_is_reversal BOOLEAN DEFAULT FALSE,
    p_reversed_entry_id BIGINT DEFAULT NULL,
    p_reversal_reason TEXT DEFAULT NULL
)
RETURNS JSONB AS $$
DECLARE
    v_journal_entry_id BIGINT;
    v_entry_number VARCHAR(50);
    v_total_debits DECIMAL(20,2) := 0;
    v_total_credits DECIMAL(20,2) := 0;
    v_line JSONB;
    v_line_id BIGINT;
    v_result JSONB;
    v_country VARCHAR(100);
    v_currency VARCHAR(3);
    v_line_customer_id VARCHAR(255);
    v_line_business_id VARCHAR(255);
    v_line_currency VARCHAR(3);
    v_customer_wallet_id BIGINT;
    v_business_wallet_id BIGINT;
    v_previous_balance DECIMAL(20,2);
    v_new_balance DECIMAL(20,2);
    v_line_debit DECIMAL(20,2);
    v_line_credit DECIMAL(20,2);
    v_ledger_debit DECIMAL(20,2);
    v_ledger_credit DECIMAL(20,2);
    v_line_account_code VARCHAR(100);
    v_ledger_targets JSONB;
    v_sequence_name TEXT;
    v_sequence_value BIGINT;
    v_fee_type VARCHAR(50);
    v_collection_method VARCHAR(50);
    v_customer_pocket_id BIGINT;
    v_is_fee_reversal BOOLEAN;
    v_original_fee_id BIGINT;
    v_fee_amount DECIMAL(20,2);
    v_fee_collection_status VARCHAR(20);
BEGIN
    -- Journal entry ID will be auto-generated by BIGSERIAL
    -- Generate unique entry_number using sequence: JE-YYYY-DDD-NNNNNN
    -- Sequence is per day to keep numbers manageable and allow for daily reset
    v_sequence_name := 'je_seq_' || TO_CHAR(CURRENT_DATE, 'YYYYMMDD');
    
    -- Create sequence if it doesn't exist (for this day)
    -- Using DO block to handle CREATE IF NOT EXISTS
    BEGIN
        EXECUTE format('CREATE SEQUENCE IF NOT EXISTS %I START 1', v_sequence_name);
    EXCEPTION WHEN duplicate_table THEN
        -- Sequence already exists, continue
        NULL;
    END;
    
    -- Get next value from sequence (atomic operation, guaranteed unique)
    EXECUTE format('SELECT nextval(%L)', v_sequence_name) INTO v_sequence_value;
    
    -- Format: JE-YYYY-DDD-NNNNNN (where NNNNNN is sequence number, zero-padded to 6 digits)
    v_entry_number := 'JE-' || TO_CHAR(CURRENT_DATE, 'YYYY') || '-' ||
                      LPAD(EXTRACT(DOY FROM CURRENT_DATE)::TEXT, 3, '0') || '-' ||
                      LPAD(v_sequence_value::TEXT, 6, '0');

    v_country := COALESCE(p_metadata->>'country', 'NG');
    v_currency := COALESCE(p_metadata->>'currency', 'NGN');

    -- Validate and calculate totals
    FOR v_line IN SELECT * FROM jsonb_array_elements(p_entry_lines) LOOP
        v_total_debits := v_total_debits + COALESCE((v_line->>'debit_amount')::DECIMAL(20,2), 0);
        v_total_credits := v_total_credits + COALESCE((v_line->>'credit_amount')::DECIMAL(20,2), 0);
    END LOOP;

    -- Check if balanced
    IF ABS(v_total_debits - v_total_credits) > 0.01 THEN
        RAISE EXCEPTION 'Journal entry not balanced: debits=%, credits=%', v_total_debits, v_total_credits;
    END IF;

    -- Reversal-link integrity: chk_je_reversal_link requires that is_reversal=TRUE iff
    -- reversed_entry_id IS NOT NULL. Validate up front to surface a clear error.
    IF p_is_reversal AND p_reversed_entry_id IS NULL THEN
        RAISE EXCEPTION 'post_journal_entry: p_is_reversal=TRUE requires p_reversed_entry_id to be non-null';
    END IF;
    IF NOT p_is_reversal AND p_reversed_entry_id IS NOT NULL THEN
        RAISE EXCEPTION 'post_journal_entry: p_reversed_entry_id supplied without p_is_reversal=TRUE';
    END IF;

    -- Create journal entry header (id auto-generated)
    INSERT INTO journal_entry (
        entry_number, reference, entry_date, posting_date, value_date,
        transaction_type, narration, total_debit_amount, total_credit_amount,
        country, currency, status, posted_by, posting_rule_id, posting_rule_version, metadata,
        is_reversal, reversed_entry_id, reversal_reason
    ) VALUES (
        v_entry_number, p_reference, CURRENT_DATE, CURRENT_DATE, CURRENT_DATE,
        p_transaction_type, p_narration, v_total_debits, v_total_credits,
        v_country, v_currency, 'posted', p_posted_by, p_posting_rule_id, p_posting_rule_version, p_metadata,
        COALESCE(p_is_reversal, FALSE), p_reversed_entry_id, p_reversal_reason
    ) RETURNING id INTO v_journal_entry_id;

    -- Create journal entry lines
    FOR v_line IN SELECT * FROM jsonb_array_elements(p_entry_lines) LOOP
        INSERT INTO journal_entry_line (
            journal_entry_id, line_number, account_code,
            debit_amount, credit_amount, customer_id, business_id,
            country, currency,
            line_narration, metadata
        ) VALUES (
            v_journal_entry_id,
            (v_line->>'line_number')::INTEGER,
            v_line->>'account_code',
            COALESCE((v_line->>'debit_amount')::DECIMAL(20,2), 0),
            COALESCE((v_line->>'credit_amount')::DECIMAL(20,2), 0),
            v_line->>'customer_id',
            v_line->>'business_id',
            COALESCE(v_line->>'country', v_country),
            COALESCE(v_line->>'currency', v_currency),
            v_line->>'line_narration',
            v_line->'metadata'
        )
        RETURNING id INTO v_line_id;

        -- Handle customer wallet ledger updates when customer_id is present
        v_line_customer_id := NULLIF(v_line->>'customer_id', '');
        v_line_business_id := NULLIF(v_line->>'business_id', '');
        v_line_account_code := NULLIF(v_line->>'account_code', '');
        v_ledger_targets := COALESCE(v_line->'ledger_targets', '[]'::jsonb);
        v_line_currency := COALESCE(v_line->>'currency', v_currency);
        v_line_debit := COALESCE((v_line->>'debit_amount')::DECIMAL(20,2), 0);
        v_line_credit := COALESCE((v_line->>'credit_amount')::DECIMAL(20,2), 0);

        -- Posting integrity: a sub-ledger target must match the GL control-account prefix.
        -- This is part of the chart-of-accounts contract, not tunable runtime data, so we
        -- hard-code the three known mappings:
        --   customer_wallet -> 2.01.001%
        --   business_wallet -> 2.01.002%
        --   customer_pocket -> 2.01.003%
        IF v_ledger_targets @> '["customer_wallet"]'::jsonb
           AND (v_line_account_code IS NULL OR v_line_account_code NOT LIKE '2.01.001%') THEN
            RETURN jsonb_build_object(
                'success', false,
                'error', format(
                    'customer_wallet ledger target requires account_code starting with 2.01.001 (got %s)',
                    COALESCE(v_line_account_code, '<null>')
                ),
                'reference', p_reference
            );
        END IF;

        IF v_ledger_targets @> '["business_wallet"]'::jsonb
           AND (v_line_account_code IS NULL OR v_line_account_code NOT LIKE '2.01.002%') THEN
            RETURN jsonb_build_object(
                'success', false,
                'error', format(
                    'business_wallet ledger target requires account_code starting with 2.01.002 (got %s)',
                    COALESCE(v_line_account_code, '<null>')
                ),
                'reference', p_reference
            );
        END IF;

        IF v_ledger_targets @> '["customer_pocket"]'::jsonb
           AND (v_line_account_code IS NULL OR v_line_account_code NOT LIKE '2.01.003%') THEN
            RETURN jsonb_build_object(
                'success', false,
                'error', format(
                    'customer_pocket ledger target requires account_code starting with 2.01.003 (got %s)',
                    COALESCE(v_line_account_code, '<null>')
                ),
                'reference', p_reference
            );
        END IF;

        IF v_line_customer_id IS NOT NULL
           AND v_ledger_targets @> '["customer_wallet"]'::jsonb THEN
            -- Resolve existing customer wallet; do NOT auto-create wallets from postings
            SELECT id
            INTO v_customer_wallet_id
            FROM customer_wallet
            WHERE customer_id = v_line_customer_id
              AND currency = v_line_currency
            LIMIT 1;

            -- If wallet does not exist, fail the posting so caller can surface a proper error
            IF v_customer_wallet_id IS NULL THEN
                RETURN jsonb_build_object(
                    'success', false,
                    'error', format(
                        'Customer wallet not found for customer_id=%s currency=%s',
                        v_line_customer_id,
                        v_line_currency
                    )
                );
            END IF;

            -- Lock the last ledger entry to prevent concurrent balance calculations
            -- This ensures atomic read-then-write for balance updates
            SELECT balance_after
            INTO v_previous_balance
            FROM customer_wallet_ledger
            WHERE customer_wallet_id = v_customer_wallet_id
            ORDER BY id DESC
            LIMIT 1
            FOR UPDATE;

            IF NOT FOUND THEN
                v_previous_balance := 0;
            END IF;

            -- Standard banking convention: credit increases liability balance (funds in),
            -- debit decreases it (funds out). The hard-coded 2.01.001 swap that previously
            -- lived here is gone; the GL line direction now propagates straight through.
            v_ledger_debit := v_line_debit;
            v_ledger_credit := v_line_credit;

            v_new_balance := v_previous_balance + v_ledger_credit - v_ledger_debit;

            INSERT INTO customer_wallet_ledger (
                customer_wallet_id,
                customer_id,
                currency,
                transaction_date,
                transaction_type,
                debit_amount,
                credit_amount,
                balance_before,
                balance_after,
                country,
                exchange_rate,
                journal_entry_id,
                journal_entry_line_id,
                reference,
                narration,
                metadata
            ) VALUES (
                v_customer_wallet_id,
                v_line_customer_id,
                v_line_currency,
                CURRENT_TIMESTAMP,
                p_transaction_type,
                v_ledger_debit,
                v_ledger_credit,
                v_previous_balance,
                v_new_balance,
                COALESCE(v_line->>'country', v_country),
                NULL,
                v_journal_entry_id,
                v_line_id,
                p_reference,
                COALESCE(v_line->>'line_narration', p_narration),
                v_line->'metadata'
            );
        END IF;

        IF v_line_business_id IS NOT NULL
           AND v_ledger_targets @> '["business_wallet"]'::jsonb THEN
            -- Resolve existing business wallet; do NOT auto-create wallets from postings
            SELECT id
            INTO v_business_wallet_id
            FROM business_wallet
            WHERE business_id = v_line_business_id
              AND currency = v_line_currency
            LIMIT 1;

            -- If wallet does not exist, fail the posting so caller can surface a proper error
            IF v_business_wallet_id IS NULL THEN
                RETURN jsonb_build_object(
                    'success', false,
                    'error', format(
                        'Business wallet not found for business_id=%s currency=%s',
                        v_line_business_id,
                        v_line_currency
                    )
                );
            END IF;

            -- Lock the last ledger entry to prevent concurrent balance calculations
            -- This ensures atomic read-then-write for balance updates
            SELECT balance_after
            INTO v_previous_balance
            FROM business_wallet_ledger
            WHERE business_wallet_id = v_business_wallet_id
            ORDER BY id DESC
            LIMIT 1
            FOR UPDATE;

            IF NOT FOUND THEN
                v_previous_balance := 0;
            END IF;

            -- Standard banking convention: credit increases liability balance (funds in),
            -- debit decreases it (funds out). The hard-coded 2.01.002 swap that previously
            -- lived here is gone; the GL line direction now propagates straight through.
            v_ledger_debit := v_line_debit;
            v_ledger_credit := v_line_credit;

            v_new_balance := v_previous_balance + v_ledger_credit - v_ledger_debit;

            INSERT INTO business_wallet_ledger (
                business_wallet_id,
                business_id,
                currency,
                transaction_date,
                transaction_type,
                debit_amount,
                credit_amount,
                balance_before,
                balance_after,
                country,
                exchange_rate,
                journal_entry_id,
                journal_entry_line_id,
                reference,
                narration,
                metadata
            ) VALUES (
                v_business_wallet_id,
                v_line_business_id,
                v_line_currency,
                CURRENT_TIMESTAMP,
                p_transaction_type,
                v_ledger_debit,
                v_ledger_credit,
                v_previous_balance,
                v_new_balance,
                COALESCE(v_line->>'country', v_country),
                NULL,
                v_journal_entry_id,
                v_line_id,
                p_reference,
                COALESCE(v_line->>'line_narration', p_narration),
                v_line->'metadata'
            );
        END IF;

        -- Handle customer pocket ledger updates when ledger_targets contains 'customer_pocket'
        IF v_line_customer_id IS NOT NULL
           AND v_ledger_targets @> '["customer_pocket"]'::jsonb THEN
            -- Extract pocket_id from metadata
            v_customer_pocket_id := NULLIF((v_line->'metadata'->>'pocket_id')::BIGINT::TEXT, '')::BIGINT;
            IF v_customer_pocket_id IS NULL THEN
                v_customer_pocket_id := NULLIF((p_metadata->>'pocket_id')::BIGINT::TEXT, '')::BIGINT;
            END IF;

            -- If pocket_id is not found, fail the posting
            IF v_customer_pocket_id IS NULL THEN
                RETURN jsonb_build_object(
                    'success', false,
                    'error', format(
                        'Pocket ID not found in metadata for customer_pocket ledger entry (customer_id=%s)',
                        v_line_customer_id
                    )
                );
            END IF;

            -- Lock the last ledger entry to prevent concurrent balance calculations
            SELECT balance_after
            INTO v_previous_balance
            FROM customer_pocket_ledger
            WHERE customer_pocket_id = v_customer_pocket_id
            ORDER BY id DESC
            LIMIT 1
            FOR UPDATE;

            IF NOT FOUND THEN
                -- No ledger entries exist yet, start with 0 balance
                v_previous_balance := 0;
            END IF;

            -- For pocket ledger:
            -- - Credit increases pocket balance (funding)
            -- - Debit decreases pocket balance (withdrawal)
            -- Account code 2.01.003 is a liability, so:
            --   - Credit to liability = increase balance = credit_amount in ledger
            --   - Debit to liability = decrease balance = debit_amount in ledger
            v_ledger_debit := v_line_debit;
            v_ledger_credit := v_line_credit;
            v_new_balance := v_previous_balance + v_ledger_credit - v_ledger_debit;

            INSERT INTO customer_pocket_ledger (
                customer_pocket_id,
                transaction_type,
                debit_amount,
                credit_amount,
                balance_before,
                balance_after,
                reference,
                transaction_date,
                journal_entry_id,
                journal_entry_line_id,
                schedule_id,
                narration,
                metadata
            ) VALUES (
                v_customer_pocket_id,
                -- Determine transaction_type: Credit = funding, Debit = withdrawal
                -- Check schedule_id to distinguish schedule_funding from manual_funding
                CASE
                    WHEN v_ledger_credit > 0 AND p_metadata->>'schedule_id' IS NOT NULL THEN 'schedule_funding'
                    WHEN v_ledger_credit > 0 THEN 'manual_funding'
                    ELSE 'manual_withdrawal'
                END,
                v_ledger_debit,
                v_ledger_credit,
                v_previous_balance,
                v_new_balance,
                p_reference,
                CURRENT_DATE,
                v_journal_entry_id,
                v_line_id,
                NULLIF((p_metadata->>'schedule_id')::BIGINT::TEXT, '')::BIGINT,
                COALESCE(v_line->>'line_narration', p_narration),
                jsonb_build_object(
                    'customer_id', v_line_customer_id,
                    'currency', v_line_currency,
                    'country', COALESCE(v_line->>'country', v_country),
                    'journal_entry_line_id', v_line_id,
                    'reference', p_reference,
                    'transaction_type', p_transaction_type
                )
            );
        END IF;

        -- Handle fee ledger updates when ledger_targets contains 'fee'.
        -- Two cases:
        --   1. Forward fee leg: line credits revenue (v_line_credit > 0) -> 'collected' row.
        --   2. Fee reversal leg: line debits revenue (v_line_debit > 0) AND the line is
        --      flagged is_fee_reversal=true (manual reversal posting rules) -> 'reversed'
        --      row linked to the original fee_ledger row via reversed_fee_id. If the
        --      original fee_ledger row cannot be found (e.g. forward leg never wrote one),
        --      we skip silently — the journal_entry already provides the audit trail and
        --      chk_fl_reversed_link forbids a 'reversed' row without an original.
        IF v_ledger_targets @> '["fee"]'::jsonb
           AND (v_line_customer_id IS NOT NULL OR v_line_business_id IS NOT NULL) THEN

            v_is_fee_reversal := COALESCE((v_line->>'is_fee_reversal')::BOOLEAN, FALSE)
                                  OR p_is_reversal;
            v_original_fee_id := NULL;
            v_fee_amount := 0;
            v_fee_collection_status := 'collected';

            IF v_is_fee_reversal AND v_line_debit > 0 THEN
                v_fee_amount := v_line_debit;
                v_fee_collection_status := 'reversed';

                -- Prefer linking via the explicit reversed_entry_id when posted from
                -- journal.Reverse; fall back to reference matching for manual reversal
                -- posting rules (e.g. funding.bank_account.reversed).
                IF p_reversed_entry_id IS NOT NULL THEN
                    SELECT id
                    INTO v_original_fee_id
                    FROM fee_ledger
                    WHERE journal_entry_id = p_reversed_entry_id
                      AND revenue_account_code = v_line_account_code
                      AND collection_status = 'collected'
                    ORDER BY id ASC
                    LIMIT 1;
                END IF;

                IF v_original_fee_id IS NULL THEN
                    SELECT id
                    INTO v_original_fee_id
                    FROM fee_ledger
                    WHERE reference = p_reference
                      AND revenue_account_code = v_line_account_code
                      AND collection_status = 'collected'
                    ORDER BY id ASC
                    LIMIT 1;
                END IF;
            ELSIF NOT v_is_fee_reversal AND v_line_credit > 0 THEN
                v_fee_amount := v_line_credit;
                v_fee_collection_status := 'collected';
            END IF;

            -- Only insert if we have a fee amount AND, for reversals, an original row to link to.
            IF v_fee_amount > 0
               AND (v_fee_collection_status <> 'reversed' OR v_original_fee_id IS NOT NULL) THEN

                v_fee_type := p_transaction_type;

                v_collection_method := CASE
                    WHEN p_transaction_type = 'wallet_funding' THEN 'bank_account'
                    WHEN p_transaction_type = 'token_generation' THEN 'wallet_debit'
                    WHEN p_transaction_type = 'token_redemption' THEN 'wallet_debit'
                    ELSE 'wallet_debit'
                END;

                INSERT INTO fee_ledger (
                    reference,
                    customer_id,
                    business_id,
                    fee_type,
                    amount,
                    currency,
                    country,
                    revenue_account_code,
                    journal_entry_id,
                    collection_method,
                    collection_status,
                    reversed_fee_id,
                    fee_date,
                    collected_at,
                    description,
                    metadata
                ) VALUES (
                    p_reference,
                    v_line_customer_id,
                    v_line_business_id,
                    v_fee_type,
                    v_fee_amount,
                    v_line_currency,
                    COALESCE(v_line->>'country', v_country),
                    v_line_account_code,
                    v_journal_entry_id,
                    v_collection_method,
                    v_fee_collection_status,
                    v_original_fee_id,
                    CURRENT_DATE,
                    CURRENT_TIMESTAMP,
                    COALESCE(v_line->>'line_narration', p_narration),
                    jsonb_build_object(
                        'journal_entry_line_id', v_line_id,
                        'reference', p_reference,
                        'transaction_type', p_transaction_type,
                        'is_fee_reversal', v_is_fee_reversal
                    )
                );
            END IF;
        END IF;
    END LOOP;

    -- Return result
    v_result := jsonb_build_object(
        'success', true,
        'journal_entry_id', v_journal_entry_id,
        'entry_number', v_entry_number,
        'total_debits', v_total_debits,
        'total_credits', v_total_credits,
        'posted_at', CURRENT_TIMESTAMP
    );

    RETURN v_result;

EXCEPTION WHEN OTHERS THEN
    -- Return error result
    RETURN jsonb_build_object(
        'success', false,
        'error', SQLERRM,
        'reference', p_reference
    );
END;
$$ LANGUAGE plpgsql;

-- Removed specialized posting functions - migrated to rule-based posting system:
-- - post_token_generation
-- - post_token_expiration_refund
-- - post_token_redemption
-- - validate_wallet_withdrawal
-- - post_wallet_withdrawal

-- Comments
COMMENT ON FUNCTION post_journal_entry IS 'Master posting function for all journal entries';

-- =====================================================
-- 18. RECONCILIATION FUNCTIONS
-- =====================================================

-- Customer wallet reconciliation
-- Sign-aware, per-currency, anchored on customer_wallet_id (so multi-currency customers
-- contribute every wallet, not just the highest-id row). The control account 2.01.001 is
-- credit-normal, so the GL liability magnitude is -net_balance; we validate that.
CREATE OR REPLACE FUNCTION reconcile_customer_wallets(p_recon_date DATE DEFAULT CURRENT_DATE)
RETURNS JSONB AS $$
DECLARE
    v_results JSONB := '[]'::jsonb;
    v_overall_matched BOOLEAN := TRUE;
    v_normal_balance VARCHAR(10);
    rec RECORD;
BEGIN
    SELECT normal_balance INTO v_normal_balance
    FROM chart_of_account
    WHERE account_code = '2.01.001';

    IF v_normal_balance IS NULL THEN
        RAISE EXCEPTION 'Control account 2.01.001 not found in chart_of_account';
    END IF;
    IF v_normal_balance <> 'credit' THEN
        RAISE EXCEPTION 'Control account 2.01.001 expected credit-normal, got %', v_normal_balance;
    END IF;

    FOR rec IN
        WITH gl AS (
            SELECT currency, -SUM(net_balance) AS gl_balance
            FROM general_ledger
            WHERE account_code = '2.01.001'
            GROUP BY currency
        ),
        latest_per_wallet AS (
            SELECT DISTINCT ON (customer_wallet_id)
                customer_wallet_id, currency, balance_after
            FROM customer_wallet_ledger
            ORDER BY customer_wallet_id, id DESC
        ),
        sub AS (
            SELECT currency, COALESCE(SUM(balance_after), 0) AS sub_balance
            FROM latest_per_wallet
            GROUP BY currency
        )
        SELECT
            COALESCE(gl.currency, sub.currency) AS currency,
            COALESCE(gl.gl_balance, 0)         AS gl_balance,
            COALESCE(sub.sub_balance, 0)       AS sub_balance
        FROM gl
        FULL OUTER JOIN sub USING (currency)
    LOOP
        DECLARE
            v_diff DECIMAL(20,2) := ABS(rec.gl_balance - rec.sub_balance);
            v_matched BOOLEAN := v_diff < 0.01;
        BEGIN
            v_overall_matched := v_overall_matched AND v_matched;
            v_results := v_results || jsonb_build_object(
                'currency', rec.currency,
                'gl_balance', rec.gl_balance,
                'subledger_balance', rec.sub_balance,
                'difference', v_diff,
                'matched', v_matched
            );
        END;
    END LOOP;

    IF NOT v_overall_matched THEN
        RAISE WARNING 'Customer wallet reconciliation FAILED: %', v_results;
    END IF;

    RETURN jsonb_build_object(
        'reconciliation_id', 'RECON_CW_' || TO_CHAR(p_recon_date, 'YYYYMMDD'),
        'control_account', '2.01.001',
        'matched', v_overall_matched,
        'currencies', v_results,
        'timestamp', NOW()
    );
END;
$$ LANGUAGE plpgsql;

-- Business wallet reconciliation (parallel to customer)
CREATE OR REPLACE FUNCTION reconcile_business_wallets(p_recon_date DATE DEFAULT CURRENT_DATE)
RETURNS JSONB AS $$
DECLARE
    v_results JSONB := '[]'::jsonb;
    v_overall_matched BOOLEAN := TRUE;
    v_normal_balance VARCHAR(10);
    rec RECORD;
BEGIN
    SELECT normal_balance INTO v_normal_balance
    FROM chart_of_account
    WHERE account_code = '2.01.002';

    IF v_normal_balance IS NULL THEN
        RAISE EXCEPTION 'Control account 2.01.002 not found in chart_of_account';
    END IF;
    IF v_normal_balance <> 'credit' THEN
        RAISE EXCEPTION 'Control account 2.01.002 expected credit-normal, got %', v_normal_balance;
    END IF;

    FOR rec IN
        WITH gl AS (
            SELECT currency, -SUM(net_balance) AS gl_balance
            FROM general_ledger
            WHERE account_code = '2.01.002'
            GROUP BY currency
        ),
        latest_per_wallet AS (
            SELECT DISTINCT ON (business_wallet_id)
                business_wallet_id, currency, balance_after
            FROM business_wallet_ledger
            ORDER BY business_wallet_id, id DESC
        ),
        sub AS (
            SELECT currency, COALESCE(SUM(balance_after), 0) AS sub_balance
            FROM latest_per_wallet
            GROUP BY currency
        )
        SELECT
            COALESCE(gl.currency, sub.currency) AS currency,
            COALESCE(gl.gl_balance, 0)         AS gl_balance,
            COALESCE(sub.sub_balance, 0)       AS sub_balance
        FROM gl
        FULL OUTER JOIN sub USING (currency)
    LOOP
        DECLARE
            v_diff DECIMAL(20,2) := ABS(rec.gl_balance - rec.sub_balance);
            v_matched BOOLEAN := v_diff < 0.01;
        BEGIN
            v_overall_matched := v_overall_matched AND v_matched;
            v_results := v_results || jsonb_build_object(
                'currency', rec.currency,
                'gl_balance', rec.gl_balance,
                'subledger_balance', rec.sub_balance,
                'difference', v_diff,
                'matched', v_matched
            );
        END;
    END LOOP;

    IF NOT v_overall_matched THEN
        RAISE WARNING 'Business wallet reconciliation FAILED: %', v_results;
    END IF;

    RETURN jsonb_build_object(
        'reconciliation_id', 'RECON_BW_' || TO_CHAR(p_recon_date, 'YYYYMMDD'),
        'control_account', '2.01.002',
        'matched', v_overall_matched,
        'currencies', v_results,
        'timestamp', NOW()
    );
END;
$$ LANGUAGE plpgsql;

-- Pocket wallet reconciliation
-- customer_pocket_ledger does not carry currency directly; pull it from customer_pocket.
CREATE OR REPLACE FUNCTION reconcile_pocket_wallets(p_recon_date DATE DEFAULT CURRENT_DATE)
RETURNS JSONB AS $$
DECLARE
    v_results JSONB := '[]'::jsonb;
    v_overall_matched BOOLEAN := TRUE;
    v_normal_balance VARCHAR(10);
    rec RECORD;
BEGIN
    SELECT normal_balance INTO v_normal_balance
    FROM chart_of_account
    WHERE account_code = '2.01.003';

    IF v_normal_balance IS NULL THEN
        RAISE EXCEPTION 'Control account 2.01.003 not found in chart_of_account';
    END IF;
    IF v_normal_balance <> 'credit' THEN
        RAISE EXCEPTION 'Control account 2.01.003 expected credit-normal, got %', v_normal_balance;
    END IF;

    FOR rec IN
        WITH gl AS (
            SELECT currency, -SUM(net_balance) AS gl_balance
            FROM general_ledger
            WHERE account_code = '2.01.003'
            GROUP BY currency
        ),
        latest_per_pocket AS (
            SELECT DISTINCT ON (cpl.customer_pocket_id)
                cpl.customer_pocket_id, cp.currency, cpl.balance_after
            FROM customer_pocket_ledger cpl
            JOIN customer_pocket cp ON cp.id = cpl.customer_pocket_id
            ORDER BY cpl.customer_pocket_id, cpl.id DESC
        ),
        sub AS (
            SELECT currency, COALESCE(SUM(balance_after), 0) AS sub_balance
            FROM latest_per_pocket
            GROUP BY currency
        )
        SELECT
            COALESCE(gl.currency, sub.currency) AS currency,
            COALESCE(gl.gl_balance, 0)         AS gl_balance,
            COALESCE(sub.sub_balance, 0)       AS sub_balance
        FROM gl
        FULL OUTER JOIN sub USING (currency)
    LOOP
        DECLARE
            v_diff DECIMAL(20,2) := ABS(rec.gl_balance - rec.sub_balance);
            v_matched BOOLEAN := v_diff < 0.01;
        BEGIN
            v_overall_matched := v_overall_matched AND v_matched;
            v_results := v_results || jsonb_build_object(
                'currency', rec.currency,
                'gl_balance', rec.gl_balance,
                'subledger_balance', rec.sub_balance,
                'difference', v_diff,
                'matched', v_matched
            );
        END;
    END LOOP;

    IF NOT v_overall_matched THEN
        RAISE WARNING 'Pocket wallet reconciliation FAILED: %', v_results;
    END IF;

    RETURN jsonb_build_object(
        'reconciliation_id', 'RECON_PW_' || TO_CHAR(p_recon_date, 'YYYYMMDD'),
        'control_account', '2.01.003',
        'matched', v_overall_matched,
        'currencies', v_results,
        'timestamp', NOW()
    );
END;
$$ LANGUAGE plpgsql;

-- Trial balance verification
-- Sign-based: gl.net_balance = debit - credit. Sums DR magnitudes (positive net_balance) vs CR
-- magnitudes (negative net_balance) and reports any account whose sign disagrees with its
-- declared normal_balance via abnormal_balance_count.
CREATE OR REPLACE FUNCTION verify_trial_balance()
RETURNS JSONB AS $$
DECLARE
    v_total_debits DECIMAL(20, 2);
    v_total_credits DECIMAL(20, 2);
    v_difference DECIMAL(20, 2);
    v_is_balanced BOOLEAN;
    v_account_count INT;
    v_abnormal INT;
    v_result JSONB;
BEGIN
    SELECT
        COALESCE(SUM(CASE WHEN gl.net_balance >= 0 THEN gl.net_balance      ELSE 0 END), 0),
        COALESCE(SUM(CASE WHEN gl.net_balance <  0 THEN ABS(gl.net_balance) ELSE 0 END), 0),
        COUNT(*)
    INTO v_total_debits, v_total_credits, v_account_count
    FROM general_ledger gl
    JOIN chart_of_account coa ON coa.account_code = gl.account_code
    WHERE coa.is_active = TRUE;

    SELECT COUNT(*) INTO v_abnormal
    FROM general_ledger gl
    JOIN chart_of_account coa ON coa.account_code = gl.account_code
    WHERE coa.is_active = TRUE
      AND ((coa.normal_balance = 'debit'  AND gl.net_balance < 0)
        OR (coa.normal_balance = 'credit' AND gl.net_balance > 0));

    v_difference := ABS(v_total_debits - v_total_credits);
    v_is_balanced := v_difference < 0.01;

    v_result := jsonb_build_object(
        'is_balanced', v_is_balanced,
        'total_debits', v_total_debits,
        'total_credits', v_total_credits,
        'difference', v_difference,
        'account_count', v_account_count,
        'abnormal_balance_count', v_abnormal,
        'timestamp', NOW()
    );

    IF NOT v_is_balanced THEN
        RAISE WARNING 'CRITICAL: Trial balance UNBALANCED. Difference: ₦%', v_difference;
    END IF;

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Master reconciliation runner
-- Overall status PASSes only if every sub-ledger reconciliation matches AND the trial balance balances.
CREATE OR REPLACE FUNCTION run_daily_reconciliations(p_recon_date DATE DEFAULT CURRENT_DATE)
RETURNS JSONB AS $$
DECLARE
    v_customer_wallet_result JSONB;
    v_business_wallet_result JSONB;
    v_pocket_wallet_result   JSONB;
    v_trial_balance_result   JSONB;
    v_overall_status VARCHAR(20);
    v_result JSONB;
BEGIN
    v_customer_wallet_result := reconcile_customer_wallets(p_recon_date);
    v_business_wallet_result := reconcile_business_wallets(p_recon_date);
    v_pocket_wallet_result   := reconcile_pocket_wallets(p_recon_date);
    v_trial_balance_result   := verify_trial_balance();

    IF (v_customer_wallet_result->>'matched')::BOOLEAN
       AND (v_business_wallet_result->>'matched')::BOOLEAN
       AND (v_pocket_wallet_result->>'matched')::BOOLEAN
       AND (v_trial_balance_result->>'is_balanced')::BOOLEAN THEN
        v_overall_status := 'PASS';
    ELSE
        v_overall_status := 'FAIL';
    END IF;

    v_result := jsonb_build_object(
        'reconciliation_date', p_recon_date,
        'overall_status', v_overall_status,
        'customer_wallets', v_customer_wallet_result,
        'business_wallets', v_business_wallet_result,
        'pocket_wallets',   v_pocket_wallet_result,
        'trial_balance',    v_trial_balance_result,
        'completed_at',     NOW()
    );

    IF v_overall_status = 'FAIL' THEN
        RAISE WARNING 'Daily reconciliation FAILED: %', v_result;
    ELSE
        RAISE NOTICE 'Daily reconciliation completed successfully';
    END IF;

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON FUNCTION reconcile_customer_wallets IS 'Daily customer wallet reconciliation - per-currency, sign-aware against GL control account 2.01.001';
COMMENT ON FUNCTION reconcile_business_wallets IS 'Daily business wallet reconciliation - per-currency, sign-aware against GL control account 2.01.002';
COMMENT ON FUNCTION reconcile_pocket_wallets   IS 'Daily customer pocket reconciliation - per-currency, sign-aware against GL control account 2.01.003';
COMMENT ON FUNCTION verify_trial_balance IS 'Verify that total debits equal total credits across all accounts (sign-based)';
COMMENT ON FUNCTION run_daily_reconciliations IS 'Master function to run all daily reconciliations and generate summary report';

-- =====================================================
-- 18.5. EXCHANGE RATE HELPER FUNCTIONS
-- =====================================================

-- Get exchange rate for a specific country, currency pair, and date
CREATE OR REPLACE FUNCTION get_exchange_rate(
    p_country VARCHAR(100),
    p_base_currency VARCHAR(3),
    p_target_currency VARCHAR(3),
    p_date DATE
)
RETURNS DECIMAL(20,8) AS $$
DECLARE
    v_rate DECIMAL(20,8);
BEGIN
    SELECT rate INTO v_rate
    FROM exchange_rate
    WHERE country = p_country
      AND base_currency = p_base_currency
      AND target_currency = p_target_currency
      AND rate_date = p_date
    ORDER BY effective_at DESC NULLS LAST
    LIMIT 1;

    IF v_rate IS NULL THEN
        RAISE EXCEPTION 'Exchange rate not found for country: %, base: %, target: %, date: %',
            p_country, p_base_currency, p_target_currency, p_date;
    END IF;

    RETURN v_rate;
END;
$$ LANGUAGE plpgsql;

-- Get latest exchange rate for a country and currency pair
CREATE OR REPLACE FUNCTION get_latest_exchange_rate(
    p_country VARCHAR(100),
    p_base_currency VARCHAR(3),
    p_target_currency VARCHAR(3)
)
RETURNS DECIMAL(20,8) AS $$
DECLARE
    v_rate DECIMAL(20,8);
BEGIN
    SELECT rate INTO v_rate
    FROM exchange_rate
    WHERE country = p_country
      AND base_currency = p_base_currency
      AND target_currency = p_target_currency
    ORDER BY rate_date DESC, effective_at DESC NULLS LAST
    LIMIT 1;

    IF v_rate IS NULL THEN
        RAISE EXCEPTION 'Exchange rate not found for country: %, base: %, target: %',
            p_country, p_base_currency, p_target_currency;
    END IF;

    RETURN v_rate;
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON FUNCTION get_exchange_rate IS 'Get exchange rate for specific country, currency pair, and date';
COMMENT ON FUNCTION get_latest_exchange_rate IS 'Get most recent exchange rate for country and currency pair';

-- =====================================================
-- 19. AUDIT AND COMPLIANCE FUNCTIONS
-- =====================================================

-- Change log table (database-level audit trail)
CREATE TABLE change_log (
    id BIGSERIAL PRIMARY KEY,
    table_name VARCHAR(100) NOT NULL,
    operation VARCHAR(10) NOT NULL CHECK (operation IN ('INSERT', 'UPDATE', 'DELETE')),
    record_id VARCHAR(255),
    old_data JSONB,
    new_data JSONB,
    changed_fields JSONB,
    user_name VARCHAR(100),
    application_name VARCHAR(100),
    client_ip INET,
    checksum VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Audit trigger function
CREATE OR REPLACE FUNCTION audit_trigger_func()
RETURNS TRIGGER AS $$
DECLARE
    v_old_data JSONB;
    v_new_data JSONB;
    v_changed_fields JSONB;
BEGIN
    IF TG_OP = 'DELETE' THEN
        v_old_data := to_jsonb(OLD);
        INSERT INTO change_log (table_name, operation, record_id, old_data, user_name, application_name, client_ip)
        VALUES (TG_TABLE_NAME, TG_OP, OLD.id, v_old_data, current_user, current_setting('application_name', true), inet_client_addr());
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' THEN
        v_old_data := to_jsonb(OLD);
        v_new_data := to_jsonb(NEW);
        SELECT jsonb_agg(key) INTO v_changed_fields
        FROM jsonb_each(v_new_data)
        WHERE v_new_data->key IS DISTINCT FROM v_old_data->key;
        INSERT INTO change_log (table_name, operation, record_id, old_data, new_data, changed_fields, user_name, application_name, client_ip)
        VALUES (TG_TABLE_NAME, TG_OP, NEW.id, v_old_data, v_new_data, v_changed_fields, current_user, current_setting('application_name', true), inet_client_addr());
        RETURN NEW;
    ELSIF TG_OP = 'INSERT' THEN
        v_new_data := to_jsonb(NEW);
        INSERT INTO change_log (table_name, operation, record_id, new_data, user_name, application_name, client_ip)
        VALUES (TG_TABLE_NAME, TG_OP, NEW.id, v_new_data, current_user, current_setting('application_name', true), inet_client_addr());
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Apply audit triggers to critical tables
CREATE TRIGGER audit_chart_of_account
    AFTER INSERT OR UPDATE OR DELETE ON chart_of_account
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_func();

CREATE TRIGGER audit_journal_entry
    AFTER INSERT OR UPDATE OR DELETE ON journal_entry
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_func();

-- Lines are the actual money-movers; audit them for forensic completeness alongside
-- the journal_entry header.
CREATE TRIGGER audit_journal_entry_line
    AFTER INSERT OR UPDATE OR DELETE ON journal_entry_line
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_func();

CREATE TRIGGER audit_general_ledger
    AFTER INSERT OR UPDATE ON general_ledger
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_func();

-- Indexes for change log
CREATE INDEX idx_change_log_table_name ON change_log(table_name);
CREATE INDEX idx_change_log_operation ON change_log(operation);
CREATE INDEX idx_change_log_created_at ON change_log(created_at);
CREATE INDEX idx_change_log_record_id ON change_log(record_id);

-- Comments
COMMENT ON TABLE change_log IS 'Comprehensive audit trail for all critical table changes';
COMMENT ON FUNCTION audit_trigger_func IS 'Generic audit trigger function';

-- =====================================================
-- 20. INITIAL CHART OF ACCOUNTS DATA
-- =====================================================

-- =====================================================
-- 20.5. CBS MODEL TABLE DEFINITIONS
-- =====================================================

-- Customer Document Table
CREATE TABLE customer_document (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL,
    document_type VARCHAR(50) NOT NULL CHECK (document_type IN ('nin', 'bvn', 'drivers_license', 'international_passport', 'voters_card', 'utility_bill', 'bank_statement', 'proof_of_address', 'selfie', 'other')),
    document_name VARCHAR(255) NOT NULL,
    document_url TEXT NOT NULL,
    document_number VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected', 'expired')),
    verified_by VARCHAR(255),
    verified_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    rejection_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE statement (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255),
    business_id VARCHAR(255),
    reference VARCHAR(100) UNIQUE NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    format VARCHAR(20) DEFAULT 'pdf' CHECK (format IN ('pdf', 'csv', 'excel')),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'generating', 'generated', 'failed')),
    file_url TEXT,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT chk_statement_entity CHECK (
        (customer_id IS NOT NULL AND business_id IS NULL) OR
        (customer_id IS NULL AND business_id IS NOT NULL)
    )
);

-- Customer Wallet Lien Table
CREATE TABLE customer_wallet_lien (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL,
    wallet_id BIGINT NOT NULL,
    lien_reference VARCHAR(100) UNIQUE NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'released', 'expired', 'cancelled')),
    reason VARCHAR(255) NOT NULL,
    description TEXT,
    placed_by VARCHAR(255),
    placed_at TIMESTAMPTZ,
    released_by VARCHAR(255),
    released_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    consumer_reference VARCHAR(100),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_cwl_customer_wallet FOREIGN KEY (wallet_id) REFERENCES customer_wallet(id)
);

-- Business Document Table
CREATE TABLE business_document (
    id BIGSERIAL PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    document_type VARCHAR(50) NOT NULL CHECK (document_type IN ('cac_certificate', 'tax_certificate', 'bank_statement', 'utility_bill', 'proof_of_address', 'director_nin', 'director_passport', 'memorandum', 'other')),
    document_name VARCHAR(255) NOT NULL,
    document_url TEXT NOT NULL,
    document_number VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected', 'expired')),
    verified_by VARCHAR(255),
    verified_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    rejection_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);


-- Business Wallet Lien Table
CREATE TABLE business_wallet_lien (
    id BIGSERIAL PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    wallet_id BIGINT NOT NULL,
    lien_reference VARCHAR(100) UNIQUE NOT NULL,
    amount DECIMAL(20,2) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'released', 'expired', 'cancelled')),
    reason VARCHAR(255) NOT NULL,
    description TEXT,
    placed_by VARCHAR(255),
    placed_at TIMESTAMPTZ,
    released_by VARCHAR(255),
    released_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    consumer_reference VARCHAR(100),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_bwl_business_wallet FOREIGN KEY (wallet_id) REFERENCES business_wallet(id)
);

-- Indexes for Customer Document
CREATE INDEX idx_cd_customer_id ON customer_document(customer_id);
CREATE INDEX idx_cd_document_type ON customer_document(document_type);
CREATE INDEX idx_cd_status ON customer_document(status);
CREATE INDEX idx_cd_verified_at ON customer_document(verified_at);
CREATE INDEX idx_cd_expires_at ON customer_document(expires_at) WHERE expires_at IS NOT NULL;

-- Indexes for Statement
CREATE INDEX idx_statement_customer_id ON statement(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_statement_business_id ON statement(business_id) WHERE business_id IS NOT NULL;
CREATE INDEX idx_statement_reference ON statement(reference);
CREATE INDEX idx_statement_status ON statement(status);
CREATE INDEX idx_statement_country ON statement(country);
CREATE INDEX idx_statement_currency ON statement(currency);

-- Indexes for Customer Wallet Lien
CREATE INDEX idx_cwlien_customer_id ON customer_wallet_lien(customer_id);
CREATE INDEX idx_cwlien_wallet_id ON customer_wallet_lien(wallet_id);
CREATE INDEX idx_cwlien_lien_reference ON customer_wallet_lien(lien_reference);
CREATE INDEX idx_cwlien_country ON customer_wallet_lien(country);
CREATE INDEX idx_cwlien_status ON customer_wallet_lien(status);
CREATE INDEX idx_cwlien_placed_at ON customer_wallet_lien(placed_at) WHERE placed_at IS NOT NULL;
CREATE INDEX idx_cwlien_expires_at ON customer_wallet_lien(expires_at) WHERE expires_at IS NOT NULL;

-- Indexes for Business Document
CREATE INDEX idx_bd_business_id ON business_document(business_id);
CREATE INDEX idx_bd_document_type ON business_document(document_type);
CREATE INDEX idx_bd_status ON business_document(status);
CREATE INDEX idx_bd_verified_at ON business_document(verified_at);
CREATE INDEX idx_bd_expires_at ON business_document(expires_at) WHERE expires_at IS NOT NULL;

-- Indexes for Business Wallet Lien
CREATE INDEX idx_bwlien_business_id ON business_wallet_lien(business_id);
CREATE INDEX idx_bwlien_wallet_id ON business_wallet_lien(wallet_id);
CREATE INDEX idx_bwlien_lien_reference ON business_wallet_lien(lien_reference);
CREATE INDEX idx_bwlien_country ON business_wallet_lien(country);
CREATE INDEX idx_bwlien_status ON business_wallet_lien(status);
CREATE INDEX idx_bwlien_placed_at ON business_wallet_lien(placed_at) WHERE placed_at IS NOT NULL;
CREATE INDEX idx_bwlien_expires_at ON business_wallet_lien(expires_at) WHERE expires_at IS NOT NULL;

-- Triggers for updated_at columns
CREATE TRIGGER trg_cd_updated_at
    BEFORE UPDATE ON customer_document
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_statement_updated_at
    BEFORE UPDATE ON statement
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_cwl_updated_at
    BEFORE UPDATE ON customer_wallet_lien
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_bd_updated_at
    BEFORE UPDATE ON business_document
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_bwl_updated_at
    BEFORE UPDATE ON business_wallet_lien
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE customer_document IS 'Customer document management with verification status tracking';
COMMENT ON TABLE statement IS 'Unified statement generation and management for both customer and business accounts';
COMMENT ON TABLE customer_wallet_lien IS 'Customer wallet funds liens for compliance and risk management';
COMMENT ON TABLE business_document IS 'Business document management with verification status tracking';
COMMENT ON TABLE business_wallet_lien IS 'Business wallet funds liens for compliance and risk management';

-- =====================================================
-- 21. INITIAL CHART OF ACCOUNTS DATA
-- =====================================================

-- Insert core accounts as defined in the design document
INSERT INTO chart_of_account (account_code, account_name, account_type, account_class, level_1, normal_balance, is_system_account, is_control_account, is_suspense_account, description) VALUES
-- ASSETS (1.xx.xxx)
-- 1.01 - Cash and Cash Equivalents
('1.01.001', 'Customer Trust Account', 'asset', '1', '1', 'debit', true, false, false, 'Pooled account at sponsor bank holding all customer/business wallet funds'),
('1.01.002', 'Cash in Transit', 'asset', '1', '1', 'debit', true, false, true, 'Funds in transit during wallet funding (temporary)'),
('1.01.004', 'Platform Operating Account', 'asset', '1', '1', 'debit', true, false, false, 'Promeys operational funds (fees, revenue, expenses)'),
('1.01.005', 'Settlement Clearing Account', 'asset', '1', '1', 'debit', true, false, true, 'Temporary holding for withdrawals before payout confirmation'),

-- 1.02 - Receivables
('1.02.001', 'Sponsor Bank Receivables', 'asset', '1', '1', 'debit', true, false, false, 'Amounts owed by sponsor bank (pending withdrawals)'),

-- 1.03 - Prepaid Expenses (only if you prepay annual services)
('1.03.001', 'Prepaid Licenses', 'asset', '1', '1', 'debit', true, false, false, 'Software and regulatory licenses paid in advance'),
('1.03.002', 'Prepaid Insurance', 'asset', '1', '1', 'debit', true, false, false, 'Insurance premiums paid in advance'),

-- 1.04 - Fixed Assets
('1.04.001', 'IT Equipment', 'asset', '1', '1', 'debit', true, false, false, 'Servers, computers, networking equipment'),
('1.04.002', 'Software Licenses (Capitalized)', 'asset', '1', '1', 'debit', true, false, false, 'Purchased software with multi-year licenses'),
('1.04.003', 'Office Equipment', 'asset', '1', '1', 'debit', true, false, false, 'Furniture, fixtures'),
('1.04.004', 'Accumulated Depreciation', 'asset', '1', '1', 'credit', true, false, false, 'Cumulative depreciation on fixed assets (contra asset)'),

-- LIABILITIES (2.xx.xxx)
-- 2.01 - Customer/Business Wallet Liabilities
('2.01.001', 'Customer Wallet Liabilities', 'liability', '2', '2', 'credit', true, true, false, 'Aggregate of all individual customer wallet balances'),
('2.01.002', 'Business Wallet Liabilities', 'liability', '2', '2', 'credit', true, true, false, 'Aggregate of all business wallet balances'),
('2.01.003', 'Customer Pocket Liabilities', 'liability', '2', '2', 'credit', true, true, false, 'Aggregate of all customer pocket balances'),

-- 2.02 - Suspense Accounts
('2.02.001', 'Token Generation Suspense', 'liability', '2', '2', 'credit', true, false, true, 'Funds held when token generated, awaiting redemption'),
('2.02.002', 'Withdrawal Suspense', 'liability', '2', '2', 'credit', true, false, true, 'Funds awaiting sponsor bank withdrawal confirmation'),

-- 2.03 - Other Payables
('2.03.001', 'Rewards Payable', 'liability', '2', '2', 'credit', true, false, false, 'Liability for points converted to wallet money (rewards claims)'),

-- EQUITY (3.xx.xxx)
-- 3.01 - Share Capital
('3.01.001', 'Authorized Share Capital', 'equity', '3', '3', 'credit', true, false, false, 'Maximum shares company can issue'),
('3.01.002', 'Issued Share Capital', 'equity', '3', '3', 'credit', true, false, false, 'Actual shares issued to shareholders'),

-- 3.03 - Retained Earnings
('3.03.001', 'Retained Earnings - Current Year', 'equity', '3', '3', 'credit', true, false, false, 'Net income for current fiscal year'),

-- REVENUE (4.xx.xxx)
-- 4.01 - Transaction Fee Revenue
('4.01.001', 'Gross Transaction Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Total fees charged to customers for all transactions (withdrawals, transfers, funding, etc.)'),
('4.01.002', 'Net Transaction Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Net revenue after deducting sponsor bank processing costs from gross transaction fees'),

-- 4.02 - Subscription Revenue
('4.02.001', 'Geo Pay Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Geo Pay subscription revenue (all tiers: Basic, Premium, Gold)'),

-- 4.03 - Other Revenue
('4.03.001', 'Interest Income', 'revenue', '4', '4', 'credit', true, false, false, 'Interest earned on customer trust account balance'),
('4.03.002', 'Penalty Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Penalty fees for failed transactions, chargebacks, or violations'),
('4.03.003', 'Physical Reverification Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Fees from Geo Pay polygon physical reverification'),
('4.03.004', 'Business License Fees', 'revenue', '4', '4', 'credit', true, false, false, 'Business licensing and regulatory fees revenue'),

-- EXPENSES (5.xx.xxx)
-- 5.01 - Direct Operating Costs
('5.01.001', 'Sponsor Bank Transaction Charges', 'expense', '5', '5', 'debit', true, false, false, 'Per-transaction fees charged by sponsor bank'),
('5.01.002', 'Sponsor Bank Processing Fees', 'expense', '5', '5', 'debit', true, false, false, 'NIBSS fees and sponsor bank commission combined (cost of processing withdrawals/transfers)'),
('5.01.003', 'Name Enquiry Fees', 'expense', '5', '5', 'debit', true, false, false, 'Fees for account name verification'),

-- 5.02 - Technology & Infrastructure
('5.02.001', 'GCP Infrastructure Costs', 'expense', '5', '5', 'debit', true, false, false, 'Cloud hosting and compute costs'),
('5.02.002', 'Software Licenses', 'expense', '5', '5', 'debit', true, false, false, 'Software subscription and licensing costs'),
('5.02.003', 'Third-Party API Costs', 'expense', '5', '5', 'debit', true, false, false, 'Costs for external APIs (KYC providers, maps, etc.)'),

-- 5.03 - Personnel
('5.03.001', 'Salaries and Wages', 'expense', '5', '5', 'debit', true, false, false, 'Employee salaries and wages'),
('5.03.002', 'Employee Benefits', 'expense', '5', '5', 'debit', true, false, false, 'Health insurance, pension contributions, etc.'),

-- 5.04 - Marketing & Sales
('5.04.001', 'Marketing Expenses', 'expense', '5', '5', 'debit', true, false, false, 'Advertising, promotions, marketing campaigns'),
('5.04.002', 'Sales Commission', 'expense', '5', '5', 'debit', true, false, false, 'Sales team commissions'),

-- 5.05 - Professional Services
('5.05.001', 'Legal Fees', 'expense', '5', '5', 'debit', true, false, false, 'Legal and compliance consulting fees'),
('5.05.002', 'Accounting Fees', 'expense', '5', '5', 'debit', true, false, false, 'Accounting and audit fees'),
('5.05.003', 'Consulting Fees', 'expense', '5', '5', 'debit', true, false, false, 'Business and technical consulting'),

-- 5.06 - Office & Administrative
('5.06.001', 'Rent and Utilities', 'expense', '5', '5', 'debit', true, false, false, 'Office rent, electricity, water, internet'),
('5.06.002', 'Office Supplies', 'expense', '5', '5', 'debit', true, false, false, 'Office supplies and equipment'),
('5.06.003', 'Insurance Premiums', 'expense', '5', '5', 'debit', true, false, false, 'Business insurance premiums (professional indemnity, cyber, D&O)'),

-- 5.07 - Compliance & Regulatory
('5.07.001', 'Regulatory Fees', 'expense', '5', '5', 'debit', true, false, false, 'CBN, CAC, and other regulatory fees'),
('5.07.002', 'KYC/AML Service Costs', 'expense', '5', '5', 'debit', true, false, false, 'Costs for KYC/AML verification services'),

-- 5.08 - Depreciation & Amortization
('5.08.001', 'Depreciation Expense', 'expense', '5', '5', 'debit', true, false, false, 'Depreciation on fixed assets'),
('5.08.002', 'Amortization Expense', 'expense', '5', '5', 'debit', true, false, false, 'Amortization of capitalized software/licenses');

-- =====================================================
-- 21. VIEWS FOR REPORTING
-- =====================================================

-- Trial Balance View
-- Sign-based routing: gl.net_balance = debit - credit. Positive => DR balance, negative => CR balance.
-- normal_balance is diagnostic (used to flag abnormal balances), not a classifier of which column to use.
-- A correct trial balance therefore always has SUM(debit_balance) = SUM(credit_balance).
CREATE VIEW trial_balance AS
SELECT
    gl.account_code,
    coa.account_name,
    coa.account_type,
    coa.account_class,
    coa.normal_balance,
    CASE WHEN gl.net_balance >= 0 THEN gl.net_balance      ELSE 0 END AS debit_balance,
    CASE WHEN gl.net_balance <  0 THEN ABS(gl.net_balance) ELSE 0 END AS credit_balance,
    CASE
        WHEN coa.normal_balance = 'debit'  AND gl.net_balance < 0 THEN TRUE
        WHEN coa.normal_balance = 'credit' AND gl.net_balance > 0 THEN TRUE
        ELSE FALSE
    END AS abnormal_balance,
    gl.net_balance,
    gl.transaction_count,
    gl.last_updated_at
FROM general_ledger gl
JOIN chart_of_account coa ON coa.account_code = gl.account_code
WHERE coa.is_active = TRUE
ORDER BY gl.account_code;

-- Balance Sheet View
-- gl.net_balance is debit - credit; flip credit-normal accounts so totals read as positive assets/liabilities/equity.
CREATE VIEW balance_sheet AS
SELECT
    coa.account_type,
    coa.account_class,
    SUM(
        CASE
            WHEN coa.normal_balance = 'credit' THEN -gl.net_balance
            ELSE gl.net_balance
        END
    ) AS total_balance,
    COUNT(*) AS account_count
FROM general_ledger gl
JOIN chart_of_account coa ON coa.account_code = gl.account_code
WHERE coa.account_type IN ('asset', 'liability', 'equity')
  AND coa.is_active = TRUE
GROUP BY coa.account_type, coa.account_class
ORDER BY coa.account_class;

-- Income Statement View
-- Same sign convention: revenue/expense as positive magnitudes from current GL balances (not period activity).
CREATE VIEW income_statement AS
SELECT
    SUM(
        CASE
            WHEN coa.account_type = 'revenue' THEN
                CASE
                    WHEN coa.normal_balance = 'credit' THEN -gl.net_balance
                    ELSE gl.net_balance
                END
            ELSE 0
        END
    ) AS total_revenue,
    SUM(
        CASE
            WHEN coa.account_type = 'expense' THEN
                CASE
                    WHEN coa.normal_balance = 'credit' THEN -gl.net_balance
                    ELSE gl.net_balance
                END
            ELSE 0
        END
    ) AS total_expenses,
    SUM(
        CASE
            WHEN coa.account_type = 'revenue' THEN
                CASE
                    WHEN coa.normal_balance = 'credit' THEN -gl.net_balance
                    ELSE gl.net_balance
                END
            ELSE 0
        END
    ) - SUM(
        CASE
            WHEN coa.account_type = 'expense' THEN
                CASE
                    WHEN coa.normal_balance = 'credit' THEN -gl.net_balance
                    ELSE gl.net_balance
                END
            ELSE 0
        END
    ) AS net_income
FROM general_ledger gl
JOIN chart_of_account coa ON coa.account_code = gl.account_code
WHERE coa.account_type IN ('revenue', 'expense')
  AND coa.is_active = TRUE;

-- Comments
-- NOTE: trial_balance, balance_sheet, and income_statement read POINT-IN-TIME GL balances
-- (since open). They are NOT period-activity views. Period analytics (revenue/expense for a
-- given window) belong in the analytics/reports modules and must scope by posting_date.
-- A formal period-close (closing entries) is out of scope until a follow-up phase.
COMMENT ON VIEW trial_balance IS 'Point-in-time trial balance: sign-based DR/CR routing from gl.net_balance; abnormal_balance flags accounts whose sign disagrees with their declared normal_balance.';
COMMENT ON VIEW balance_sheet IS 'Point-in-time balance sheet by account type/class; credit-normal balances presented as positive magnitudes.';
COMMENT ON VIEW income_statement IS 'Point-in-time (since-open) P&L totals from GL balances: positive revenue/expense magnitudes; net_income = revenue - expense. TODO: superseded by period analytics once period-close lands.';

-- =====================================================
-- 22. DATA INTEGRITY CONSTRAINTS
-- =====================================================

-- Function to validate journal entry balance before posting
CREATE OR REPLACE FUNCTION validate_journal_entry_balance()
RETURNS TRIGGER AS $$
DECLARE
    total_debits DECIMAL(20,2);
    total_credits DECIMAL(20,2);
BEGIN
    SELECT
        COALESCE(SUM(debit_amount), 0),
        COALESCE(SUM(credit_amount), 0)
    INTO total_debits, total_credits
    FROM journal_entry_line
    WHERE journal_entry_id = NEW.journal_entry_id;

    IF ABS(total_debits - total_credits) > 0.01 THEN
        RAISE EXCEPTION 'Journal entry % is not balanced: debits=%, credits=%',
            NEW.journal_entry_id, total_debits, total_credits;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function to validate wallet debit operations against available balance
CREATE OR REPLACE FUNCTION validate_wallet_debit_with_liens()
RETURNS TRIGGER AS $$
DECLARE
    v_customer_id VARCHAR(255);
    v_business_id VARCHAR(255);
    v_debit_amount DECIMAL(20,2);
    v_available_balance DECIMAL(20,2);
    v_currency VARCHAR(3) := 'NGN';
BEGIN
    -- Only validate for wallet liability accounts (Customer/Business Wallet Liabilities)
    IF NEW.account_code NOT IN ('2.01.001', '2.01.002') OR NEW.debit_amount IS NULL OR NEW.debit_amount = 0 THEN
        RETURN NEW;
    END IF;

    v_customer_id := NEW.customer_id;
    v_business_id := NEW.business_id;
    v_debit_amount := NEW.debit_amount;

    -- Validate customer wallet debit
    IF NEW.account_code = '2.01.001' AND v_customer_id IS NOT NULL THEN
        v_available_balance := get_customer_available_balance(v_customer_id, v_currency);

        IF v_available_balance < v_debit_amount THEN
            RAISE EXCEPTION 'Insufficient available balance for customer %. Required: %, Available: % (including liens)',
                v_customer_id, v_debit_amount, v_available_balance;
        END IF;
    END IF;

    -- Validate business wallet debit
    IF NEW.account_code = '2.01.002' AND v_business_id IS NOT NULL THEN
        v_available_balance := get_business_available_balance(v_business_id, v_currency);

        IF v_available_balance < v_debit_amount THEN
            RAISE EXCEPTION 'Insufficient available balance for business %. Required: %, Available: % (including liens)',
                v_business_id, v_debit_amount, v_available_balance;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function to validate lien placement doesn't exceed available balance
CREATE OR REPLACE FUNCTION validate_lien_placement()
RETURNS TRIGGER AS $$
DECLARE
    v_current_available_balance DECIMAL(20,2);
    v_currency VARCHAR(3);
BEGIN
    -- Only validate for new active liens
    IF NEW.status != 'active' THEN
        RETURN NEW;
    END IF;

    v_currency := COALESCE(NEW.currency, 'NGN');

    -- Check if this is a customer or business lien table
    IF TG_TABLE_NAME = 'customer_wallet_lien' THEN
        -- Get current available balance before this lien
        SELECT (balances->>'available_balance')::DECIMAL(20,2)
        INTO v_current_available_balance
        FROM (
            SELECT get_customer_wallet_balances(NEW.customer_id, v_currency) as balances
        ) balance_check;

        -- Add back any existing active liens for this placement to get the true available balance
        SELECT v_current_available_balance + COALESCE(SUM(amount), 0)
        INTO v_current_available_balance
        FROM customer_wallet_lien
        WHERE customer_id = NEW.customer_id
          AND wallet_id = NEW.wallet_id
          AND status = 'active'
          AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)
          AND id != NEW.id; -- Exclude current record in case of update

        IF v_current_available_balance < NEW.amount THEN
            RAISE EXCEPTION 'Cannot place lien of % on customer % wallet. Available balance: %',
                NEW.amount, NEW.customer_id, v_current_available_balance;
        END IF;

    ELSIF TG_TABLE_NAME = 'business_wallet_lien' THEN
        -- Get current available balance before this lien
        SELECT (balances->>'available_balance')::DECIMAL(20,2)
        INTO v_current_available_balance
        FROM (
            SELECT get_business_wallet_balances(NEW.business_id, v_currency) as balances
        ) balance_check;

        -- Add back any existing active liens for this placement to get the true available balance
        SELECT v_current_available_balance + COALESCE(SUM(amount), 0)
        INTO v_current_available_balance
        FROM business_wallet_lien
        WHERE business_id = NEW.business_id
          AND wallet_id = NEW.wallet_id
          AND status = 'active'
          AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)
          AND id != NEW.id; -- Exclude current record in case of update

        IF v_current_available_balance < NEW.amount THEN
            RAISE EXCEPTION 'Cannot place lien of % on business % wallet. Available balance: %',
                NEW.amount, NEW.business_id, v_current_available_balance;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers for validation
CREATE CONSTRAINT TRIGGER trg_validate_journal_balance
    AFTER INSERT OR UPDATE ON journal_entry_line
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
    EXECUTE FUNCTION validate_journal_entry_balance();

CREATE TRIGGER trg_validate_wallet_debit_balance
    BEFORE INSERT ON journal_entry_line
    FOR EACH ROW
    EXECUTE FUNCTION validate_wallet_debit_with_liens();

CREATE TRIGGER trg_validate_customer_lien_placement
    BEFORE INSERT OR UPDATE ON customer_wallet_lien
    FOR EACH ROW
    EXECUTE FUNCTION validate_lien_placement();

CREATE TRIGGER trg_validate_business_lien_placement
    BEFORE INSERT OR UPDATE ON business_wallet_lien
    FOR EACH ROW
    EXECUTE FUNCTION validate_lien_placement();

-- =====================================================
-- 23. PERFORMANCE OPTIMIZATION
-- =====================================================

-- Partial indexes for performance
CREATE INDEX idx_je_posted_entries ON journal_entry(entry_date DESC)
    WHERE status = 'posted';

CREATE INDEX idx_tl_recent_transactions ON transaction(initiated_at DESC)
    WHERE status IN ('initiated', 'pending', 'processing');

-- Comments
COMMENT ON INDEX idx_je_posted_entries IS 'Optimize queries for posted journal entries';
COMMENT ON INDEX idx_tl_recent_transactions IS 'Optimize active transaction queries';

-- =====================================================
-- MIGRATION COMPLETE
-- =====================================================

-- Final verification function
CREATE OR REPLACE FUNCTION verify_migration_integrity()
RETURNS JSONB AS $$
DECLARE
    v_table_count INT;
    v_function_count INT;
    v_trigger_count INT;
    v_index_count INT;
    v_coa_count INT;
    v_result JSONB;
BEGIN
    -- Count created objects
    SELECT COUNT(*) INTO v_table_count
    FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name IN (
        'chart_of_account', 'journal_entry', 'journal_entry_line',
        'general_ledger', 'customer_wallet_ledger', 'business_wallet_ledger',
        'transaction', 'fee_ledger', 'sponsor', 'sponsor_nostro_account',
        'sponsor_instruction', 'shadow_nostro_ledger',
        'reconciliation_record', 'reconciliation_item', 'reconciliation_exception_item', 'posting_rule',
        'transaction_history', 'change_log',
        'funding_method'
    );

    SELECT COUNT(*) INTO v_function_count
    FROM information_schema.routines
    WHERE routine_schema = 'public' AND routine_type = 'FUNCTION';

    SELECT COUNT(*) INTO v_trigger_count
    FROM information_schema.triggers
    WHERE trigger_schema = 'public';

    SELECT COUNT(*) INTO v_index_count
    FROM pg_indexes
    WHERE schemaname = 'public';

    SELECT COUNT(*) INTO v_coa_count
    FROM chart_of_account;

    v_result := jsonb_build_object(
        'migration_status', 'SUCCESS',
        'tables_created', v_table_count,
        'functions_created', v_function_count,
        'triggers_created', v_trigger_count,
        'indexes_created', v_index_count,
        'chart_of_account_seeded', v_coa_count,
        'migration_completed_at', NOW()
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Run verification
SELECT verify_migration_integrity();

-- =====================================================
-- PLUGGABLE FUNDING ARCHITECTURE
-- =====================================================
-- Description: Provider-agnostic funding system with fraud prevention
-- Phase: Phase 1 Foundation

-- =====================================================
-- FUNDING METHOD TABLE
-- =====================================================
-- Schema conforms to internal/banking/fundingmethod model.
-- Uses owner_id + owner_type (polymorphic); id is ULID string.

DROP TABLE IF EXISTS funding_method CASCADE;

CREATE TABLE funding_method (
  id VARCHAR(36) PRIMARY KEY,

  -- Owner (polymorphic: customer or business)
  owner_id VARCHAR(255) NOT NULL,
  owner_type VARCHAR(50) NOT NULL,

  -- Method details
  type VARCHAR(50) NOT NULL,
  provider VARCHAR(50) NOT NULL,
  status VARCHAR(50) DEFAULT 'active' NOT NULL,
  is_default BOOLEAN DEFAULT FALSE NOT NULL,

  -- Display details
  label VARCHAR(255),
  last4 VARCHAR(4),
  expiry_month INT,
  expiry_year INT,
  card_brand VARCHAR(50),
  bank_name VARCHAR(255),
  bank_code VARCHAR(20),
  account_number VARCHAR(50),
  account_name VARCHAR(255),

  -- Currency/country
  currency VARCHAR(3) NOT NULL,
  country VARCHAR(2) NOT NULL,

  -- Usage tracking
  last_used_at TIMESTAMPTZ,
  usage_count INT DEFAULT 0,

  -- Metadata
  metadata JSONB,

  -- Timestamps
  created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
  updated_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
  deleted_at TIMESTAMPTZ
);

-- Indexes
CREATE INDEX idx_funding_method_owner_id ON funding_method(owner_id);
CREATE INDEX idx_funding_method_owner_type ON funding_method(owner_type);
CREATE INDEX idx_funding_method_owner ON funding_method(owner_id, owner_type);
CREATE INDEX idx_funding_method_type ON funding_method(type);
CREATE INDEX idx_funding_method_status ON funding_method(status) WHERE status = 'active';
CREATE INDEX idx_funding_method_is_default ON funding_method(is_default) WHERE is_default = TRUE;
CREATE INDEX idx_funding_method_alive ON funding_method(owner_id, owner_type) WHERE deleted_at IS NULL;

-- Trigger
CREATE TRIGGER update_funding_method_updated_at
  BEFORE UPDATE ON funding_method
  FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Unique constraint: only one default per owner
CREATE UNIQUE INDEX idx_funding_method_owner_default
  ON funding_method(owner_id, owner_type)
  WHERE is_default = TRUE AND deleted_at IS NULL;

COMMENT ON TABLE funding_method IS 'Stores saved funding methods (cards, bank accounts, mandates, virtual accounts). Soft-removed rows set deleted_at; status remains for lifecycle (e.g. inactive until mandate).';

-- VIRTUAL ACCOUNT TABLE
-- Stores virtual account details for funding transactions
-- instead of embedding them in transaction.metadata JSONB.

CREATE TABLE IF NOT EXISTS virtual_account (
    id                BIGSERIAL PRIMARY KEY,
    funding_method_id  VARCHAR(36),
    owner_type        VARCHAR(20) NOT NULL CHECK (owner_type IN ('customer', 'business')),
    wallet_id         BIGINT NOT NULL,
    account_number    VARCHAR(20) NOT NULL,
    account_name      VARCHAR(100) NOT NULL,
    bank_name         VARCHAR(100) NOT NULL,
    bank_code         VARCHAR(10),
    expected_amount   DECIMAL(20,2) NOT NULL,
    permanent         BOOLEAN NOT NULL DEFAULT FALSE,
    provider          VARCHAR(50) NOT NULL,
    expires_at        TIMESTAMPTZ,
    deleted_at        TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_va_funding_method
        FOREIGN KEY (funding_method_id) REFERENCES funding_method(id) ON DELETE SET NULL
);

CREATE INDEX idx_va_account_number ON virtual_account(account_number);
CREATE INDEX idx_va_wallet_id ON virtual_account(wallet_id);
CREATE INDEX idx_va_funding_method ON virtual_account(funding_method_id) WHERE funding_method_id IS NOT NULL;
CREATE UNIQUE INDEX idx_va_permanent_per_wallet_provider ON virtual_account(owner_type, wallet_id, provider) WHERE permanent = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_va_deleted_at ON virtual_account(deleted_at) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_va_updated_at
    BEFORE UPDATE ON virtual_account
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE virtual_account IS 'Stores virtual account details for funding transactions';

-- =====================================================
-- KYC/KYB TRANSACTION LIMITS & AUDIT LOG
-- =====================================================

-- Transaction limits table for KYC tier enforcement
CREATE TABLE IF NOT EXISTS transaction_limit (
  id BIGSERIAL PRIMARY KEY,
  customer_id VARCHAR(36),
  business_id VARCHAR(36),
  date DATE NOT NULL,
  deposit_total DECIMAL(15,2) DEFAULT 0,
  withdrawal_total DECIMAL(15,2) DEFAULT 0,
  transaction_count INT DEFAULT 0,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),

  -- Ensure only one limit record per account per day
  CONSTRAINT unique_customer_date UNIQUE(customer_id, date),
  CONSTRAINT unique_business_date UNIQUE(business_id, date),

  -- Ensure either customer_id or business_id is set (not both, not neither)
  CONSTRAINT check_account_type CHECK (
    (customer_id IS NOT NULL AND business_id IS NULL) OR
    (customer_id IS NULL AND business_id IS NOT NULL)
  )
);

-- Indexes for fast lookups
CREATE INDEX IF NOT EXISTS idx_transaction_limit_customer_date
  ON transaction_limit(customer_id, date)
  WHERE customer_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_transaction_limit_business_date
  ON transaction_limit(business_id, date)
  WHERE business_id IS NOT NULL;

-- Add updated_at trigger
CREATE TRIGGER trg_transaction_limit_updated_at
  BEFORE UPDATE ON transaction_limit
  FOR EACH ROW
  EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE transaction_limit IS 'Tracks daily transaction totals for KYC tier limit enforcement';

-- Function to check transaction limits
CREATE OR REPLACE FUNCTION check_transaction_limit(
  p_customer_id VARCHAR(36),
  p_business_id VARCHAR(36),
  p_kyc_level INTEGER,
  p_type VARCHAR(20), -- 'deposit' or 'withdrawal'
  p_amount DECIMAL(15,2),
  p_current_balance DECIMAL(15,2) DEFAULT 0,
  p_date DATE DEFAULT CURRENT_DATE
) RETURNS TABLE (
  allowed BOOLEAN,
  reason TEXT,
  current_deposit_total DECIMAL(15,2),
  current_withdrawal_total DECIMAL(15,2),
  daily_deposit_limit DECIMAL(15,2),
  daily_withdrawal_limit DECIMAL(15,2),
  cumulative_balance_limit DECIMAL(15,2)
) AS $$
DECLARE
  v_current_deposit DECIMAL(15,2) := 0;
  v_current_withdrawal DECIMAL(15,2) := 0;
  v_deposit_limit DECIMAL(15,2);
  v_withdrawal_limit DECIMAL(15,2);
  v_balance_limit DECIMAL(15,2);
  v_new_total DECIMAL(15,2);
BEGIN
  -- Get current totals for the day (create row if missing for consistency)
  IF p_customer_id IS NOT NULL THEN
    -- Ensure row exists (for consistency with enforce_transaction_limit)
    INSERT INTO transaction_limit (customer_id, date, deposit_total, withdrawal_total, transaction_count)
    VALUES (p_customer_id, p_date, 0, 0, 0)
    ON CONFLICT (customer_id, date)
    DO NOTHING;

    SELECT COALESCE(deposit_total, 0), COALESCE(withdrawal_total, 0)
    INTO v_current_deposit, v_current_withdrawal
    FROM transaction_limit
    WHERE customer_id = p_customer_id AND date = p_date
    FOR UPDATE;
  ELSIF p_business_id IS NOT NULL THEN
    -- Ensure row exists (for consistency with enforce_transaction_limit)
    INSERT INTO transaction_limit (business_id, date, deposit_total, withdrawal_total, transaction_count)
    VALUES (p_business_id, p_date, 0, 0, 0)
    ON CONFLICT (business_id, date)
    DO NOTHING;

    SELECT COALESCE(deposit_total, 0), COALESCE(withdrawal_total, 0)
    INTO v_current_deposit, v_current_withdrawal
    FROM transaction_limit
    WHERE business_id = p_business_id AND date = p_date
    FOR UPDATE;
  END IF;

  -- Get tier limits based on kyc_level (CBN-compliant values)
  CASE p_kyc_level
    WHEN 1 THEN
      v_deposit_limit := 300000;        -- ₦300K daily deposit
      v_withdrawal_limit := 300000;     -- ₦300K daily withdrawal
      v_balance_limit := 500000;        -- ₦500K cumulative balance
    WHEN 2 THEN
      v_deposit_limit := 5000000;       -- ₦5M daily deposit
      v_withdrawal_limit := 5000000;    -- ₦5M daily withdrawal
      v_balance_limit := 10000000;      -- ₦10M cumulative balance
    WHEN 3 THEN
      v_deposit_limit := NULL;          -- Unlimited daily deposit
      v_withdrawal_limit := NULL;       -- Unlimited daily withdrawal
      v_balance_limit := NULL;          -- Unlimited cumulative balance
    ELSE
      v_deposit_limit := 0;
      v_withdrawal_limit := 0;
      v_balance_limit := 0;
  END CASE;

  -- Check deposit limit
  IF p_type = 'deposit' THEN
    v_new_total := v_current_deposit + p_amount;

    IF v_deposit_limit IS NOT NULL AND v_new_total > v_deposit_limit THEN
      RETURN QUERY SELECT
        FALSE,
        format('Daily deposit limit of ₦%s exceeded. Current total: ₦%s, attempted deposit: ₦%s would result in ₦%s. Upgrade to higher tier for increased limits.',
          v_deposit_limit::TEXT, v_current_deposit::TEXT, p_amount::TEXT, v_new_total::TEXT),
        v_current_deposit,
        v_current_withdrawal,
        v_deposit_limit,
        v_withdrawal_limit,
        v_balance_limit;
      RETURN;
    END IF;

    -- Check cumulative balance limit (TIER_1 only)
    IF p_kyc_level = 1 AND v_balance_limit IS NOT NULL THEN
      IF (p_current_balance + p_amount) > v_balance_limit THEN
        RETURN QUERY SELECT
          FALSE,
          format('Cumulative balance limit of ₦%s would be exceeded. Current balance: ₦%s. Upgrade to TIER_2 to remove this limit.',
            v_balance_limit::TEXT, p_current_balance::TEXT),
          v_current_deposit,
          v_current_withdrawal,
          v_deposit_limit,
          v_withdrawal_limit,
          v_balance_limit;
        RETURN;
      END IF;
    END IF;
  END IF;

  -- Check withdrawal limit
  IF p_type = 'withdrawal' THEN
    v_new_total := v_current_withdrawal + p_amount;

    IF v_withdrawal_limit IS NOT NULL AND v_new_total > v_withdrawal_limit THEN
      RETURN QUERY SELECT
        FALSE,
        format('Daily withdrawal limit of ₦%s exceeded. Current: ₦%s. Upgrade to higher tier for increased limits.',
          v_withdrawal_limit::TEXT, v_current_withdrawal::TEXT),
        v_current_deposit,
        v_current_withdrawal,
        v_deposit_limit,
        v_withdrawal_limit,
        v_balance_limit;
      RETURN;
    END IF;
  END IF;

  -- Transaction allowed
  RETURN QUERY SELECT
    TRUE,
    NULL::TEXT,
    v_current_deposit,
    v_current_withdrawal,
    v_deposit_limit,
    v_withdrawal_limit,
    v_balance_limit;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION check_transaction_limit IS 'Checks if a transaction is within KYC tier limits. Returns allowed flag and reason if blocked.';

-- Function to atomically enforce and track transaction limits
-- This function is intended to be called from within the same database transaction
-- that performs the actual wallet/ledger posting to avoid race conditions.
CREATE OR REPLACE FUNCTION enforce_transaction_limit(
  p_customer_id VARCHAR(36),
  p_business_id VARCHAR(36),
  p_kyc_level INTEGER,
  p_type VARCHAR(20), -- 'deposit' or 'withdrawal'
  p_amount DECIMAL(15,2),
  p_current_balance DECIMAL(15,2) DEFAULT 0,
  p_date DATE DEFAULT CURRENT_DATE
) RETURNS TABLE (
  allowed BOOLEAN,
  reason TEXT,
  current_deposit_total DECIMAL(15,2),
  current_withdrawal_total DECIMAL(15,2),
  daily_deposit_limit DECIMAL(15,2),
  daily_withdrawal_limit DECIMAL(15,2),
  cumulative_balance_limit DECIMAL(15,2)
) AS $$
DECLARE
  v_current_deposit DECIMAL(15,2) := 0;
  v_current_withdrawal DECIMAL(15,2) := 0;
  v_deposit_limit DECIMAL(15,2);
  v_withdrawal_limit DECIMAL(15,2);
  v_balance_limit DECIMAL(15,2);
  v_new_deposit_total DECIMAL(15,2);
  v_new_withdrawal_total DECIMAL(15,2);
BEGIN
  -- Lock or create the row for this customer/business and date
  IF p_customer_id IS NOT NULL THEN
    INSERT INTO transaction_limit (customer_id, date, deposit_total, withdrawal_total, transaction_count)
    VALUES (p_customer_id, p_date, 0, 0, 0)
    ON CONFLICT (customer_id, date)
    DO NOTHING;

    SELECT COALESCE(deposit_total, 0), COALESCE(withdrawal_total, 0)
    INTO v_current_deposit, v_current_withdrawal
    FROM transaction_limit
    WHERE customer_id = p_customer_id AND date = p_date
    FOR UPDATE;
  ELSIF p_business_id IS NOT NULL THEN
    INSERT INTO transaction_limit (business_id, date, deposit_total, withdrawal_total, transaction_count)
    VALUES (p_business_id, p_date, 0, 0, 0)
    ON CONFLICT (business_id, date)
    DO NOTHING;

    SELECT COALESCE(deposit_total, 0), COALESCE(withdrawal_total, 0)
    INTO v_current_deposit, v_current_withdrawal
    FROM transaction_limit
    WHERE business_id = p_business_id AND date = p_date
    FOR UPDATE;
  END IF;

  -- Get tier limits based on kyc_level (CBN-compliant values)
  CASE p_kyc_level
    WHEN 1 THEN
      v_deposit_limit := 300000;        -- ₦300K daily deposit
      v_withdrawal_limit := 300000;     -- ₦300K daily withdrawal
      v_balance_limit := 500000;        -- ₦500K cumulative balance
    WHEN 2 THEN
      v_deposit_limit := 5000000;       -- ₦5M daily deposit
      v_withdrawal_limit := 5000000;    -- ₦5M daily withdrawal
      v_balance_limit := 10000000;      -- ₦10M cumulative balance
    WHEN 3 THEN
      v_deposit_limit := NULL;          -- Unlimited daily deposit
      v_withdrawal_limit := NULL;       -- Unlimited daily withdrawal
      v_balance_limit := NULL;          -- Unlimited cumulative balance
    ELSE
      v_deposit_limit := 0;
      v_withdrawal_limit := 0;
      v_balance_limit := 0;
  END CASE;

  v_new_deposit_total := v_current_deposit;
  v_new_withdrawal_total := v_current_withdrawal;

  -- Enforce deposit limits (including cumulative balance where applicable)
  IF p_type = 'deposit' THEN
    v_new_deposit_total := v_current_deposit + p_amount;

    IF v_deposit_limit IS NOT NULL AND v_new_deposit_total > v_deposit_limit THEN
      RETURN QUERY SELECT
        FALSE,
        format('Daily deposit limit of ₦%s exceeded. Current total: ₦%s, attempted deposit: ₦%s would result in ₦%s. Upgrade to higher tier for increased limits.',
          v_deposit_limit::TEXT, v_current_deposit::TEXT, p_amount::TEXT, v_new_deposit_total::TEXT),
        v_current_deposit,
        v_current_withdrawal,
        v_deposit_limit,
        v_withdrawal_limit,
        v_balance_limit;
      RETURN;
    END IF;

    -- Check cumulative balance limit (TIER_1 only)
    IF p_kyc_level = 1 AND v_balance_limit IS NOT NULL THEN
      IF (p_current_balance + p_amount) > v_balance_limit THEN
        RETURN QUERY SELECT
          FALSE,
          format('Cumulative balance limit of ₦%s would be exceeded. Current balance: ₦%s. Upgrade to TIER_2 to remove this limit.',
            v_balance_limit::TEXT, p_current_balance::TEXT),
          v_current_deposit,
          v_current_withdrawal,
          v_deposit_limit,
          v_withdrawal_limit,
          v_balance_limit;
        RETURN;
      END IF;
    END IF;
  END IF;

  -- Enforce withdrawal limits
  IF p_type = 'withdrawal' THEN
    v_new_withdrawal_total := v_current_withdrawal + p_amount;

    IF v_withdrawal_limit IS NOT NULL AND v_new_withdrawal_total > v_withdrawal_limit THEN
      RETURN QUERY SELECT
        FALSE,
        format('Daily withdrawal limit of ₦%s exceeded. Current: ₦%s. Upgrade to higher tier for increased limits.',
          v_withdrawal_limit::TEXT, v_current_withdrawal::TEXT),
        v_current_deposit,
        v_current_withdrawal,
        v_deposit_limit,
        v_withdrawal_limit,
        v_balance_limit;
      RETURN;
    END IF;
  END IF;

  -- If we reach here, the transaction is allowed; update the totals atomically
  IF p_customer_id IS NOT NULL THEN
    UPDATE transaction_limit
    SET
      deposit_total = v_new_deposit_total,
      withdrawal_total = v_new_withdrawal_total,
      transaction_count = transaction_count + 1,
      updated_at = NOW()
    WHERE customer_id = p_customer_id AND date = p_date;
  ELSIF p_business_id IS NOT NULL THEN
    UPDATE transaction_limit
    SET
      deposit_total = v_new_deposit_total,
      withdrawal_total = v_new_withdrawal_total,
      transaction_count = transaction_count + 1,
      updated_at = NOW()
    WHERE business_id = p_business_id AND date = p_date;
  END IF;

  RETURN QUERY SELECT
    TRUE,
    NULL::TEXT,
    v_current_deposit,
    v_current_withdrawal,
    v_deposit_limit,
    v_withdrawal_limit,
    v_balance_limit;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION enforce_transaction_limit IS 'Atomically enforces and tracks KYC tier transaction limits with row-level locking';

-- Reverse transaction limit adjustments (used for token expiration refunds)
CREATE OR REPLACE FUNCTION reverse_transaction_limit(
  p_customer_id VARCHAR(36),
  p_business_id VARCHAR(36),
  p_type VARCHAR(20), -- 'deposit' or 'withdrawal'
  p_amount DECIMAL(15,2),
  p_date DATE DEFAULT CURRENT_DATE
) RETURNS BOOLEAN AS $$
DECLARE
  v_affected_rows INTEGER := 0;
BEGIN
  IF p_customer_id IS NOT NULL THEN
    UPDATE transaction_limit
    SET
      deposit_total = CASE
        WHEN p_type = 'deposit' THEN GREATEST(0, deposit_total - p_amount)
        ELSE deposit_total
      END,
      withdrawal_total = CASE
        WHEN p_type = 'withdrawal' THEN GREATEST(0, withdrawal_total - p_amount)
        ELSE withdrawal_total
      END,
      transaction_count = GREATEST(0, transaction_count - 1),
      updated_at = NOW()
    WHERE customer_id = p_customer_id AND date = p_date;

    GET DIAGNOSTICS v_affected_rows = ROW_COUNT;
  ELSIF p_business_id IS NOT NULL THEN
    UPDATE transaction_limit
    SET
      deposit_total = CASE
        WHEN p_type = 'deposit' THEN GREATEST(0, deposit_total - p_amount)
        ELSE deposit_total
      END,
      withdrawal_total = CASE
        WHEN p_type = 'withdrawal' THEN GREATEST(0, withdrawal_total - p_amount)
        ELSE withdrawal_total
      END,
      transaction_count = GREATEST(0, transaction_count - 1),
      updated_at = NOW()
    WHERE business_id = p_business_id AND date = p_date;

    GET DIAGNOSTICS v_affected_rows = ROW_COUNT;
  END IF;

  RETURN v_affected_rows > 0;
END;
$$ LANGUAGE plpgsql;

-- Helper to calculate outstanding token exposure for a customer
-- NOTE: With lien-based token holds, token exposure is reflected in get_customer_available_balance
-- which already subtracts liens from total balance. Use this function only when NOT using liens.
CREATE OR REPLACE FUNCTION get_outstanding_token_exposure(
  p_customer_id VARCHAR(36),
  p_currency VARCHAR(3) DEFAULT 'NGN'
) RETURNS DECIMAL(20,2) AS $$
DECLARE
  v_exposure DECIMAL(20,2);
BEGIN
  -- Returns 0 for tokens that have active liens, since liens reduce available balance
  SELECT COALESCE(SUM(t.amount), 0)
  INTO v_exposure
  FROM token t
  WHERE t.sender_id = p_customer_id
    AND t.currency = p_currency
    AND t.status IN ('pending', 'approved')
    AND t.expires_at > NOW()
    AND (t.lien_reference IS NULL OR t.lien_status = 'released');

  RETURN v_exposure;
END;
$$ LANGUAGE plpgsql;

-- Helper to calculate effective balance for KYC limits
-- With lien-based token holds, token amounts are already reflected in available balance
-- so we don't double-count by adding token exposure separately
CREATE OR REPLACE FUNCTION get_effective_balance_for_limits(
  p_customer_id VARCHAR(36),
  p_currency VARCHAR(3) DEFAULT 'NGN'
) RETURNS DECIMAL(20,2) AS $$
DECLARE
  v_wallet_balance DECIMAL(20,2);
  v_pocket_balance DECIMAL(20,2);
BEGIN
  -- Get wallet balance (lien-adjusted available balance)
  v_wallet_balance := get_customer_available_balance(p_customer_id, p_currency);

  -- Get total pocket balances (CRITICAL: includes pockets in cumulative balance for KYC)
  v_pocket_balance := get_customer_total_pocket_balance(p_customer_id, p_currency);

  -- Return total effective balance (wallet + pockets only)
  -- Token exposure is already accounted for in wallet_balance via liens
  RETURN v_wallet_balance + v_pocket_balance;
END;
$$ LANGUAGE plpgsql;

-- KYC Audit Log table
CREATE TABLE IF NOT EXISTS kyc_audit_log (
  id VARCHAR(26) PRIMARY KEY,
  customer_id VARCHAR(36),
  business_id VARCHAR(36),
  action VARCHAR(20) NOT NULL CHECK (action IN ('CREATED', 'UPDATED', 'VERIFIED', 'REJECTED', 'DELETED', 'VIEWED')),
  field_changed VARCHAR(100),
  previous_value TEXT, -- Encrypted if sensitive
  new_value TEXT, -- Encrypted if sensitive
  changed_by VARCHAR(100) NOT NULL, -- user_id, 'SYSTEM', 'SMILE_ID'
  reason TEXT,
  ip_address INET,
  user_agent TEXT,
  metadata JSONB DEFAULT '{}',
  created_at TIMESTAMPTZ DEFAULT NOW(),

  -- Ensure either customer_id or business_id is set
  CONSTRAINT check_audit_account_type CHECK (
    (customer_id IS NOT NULL AND business_id IS NULL) OR
    (customer_id IS NULL AND business_id IS NOT NULL)
  )
);

-- Indexes for audit queries
CREATE INDEX IF NOT EXISTS idx_kyc_audit_customer
  ON kyc_audit_log(customer_id, created_at DESC)
  WHERE customer_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_kyc_audit_business
  ON kyc_audit_log(business_id, created_at DESC)
  WHERE business_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_kyc_audit_action
  ON kyc_audit_log(action, created_at DESC);

COMMENT ON TABLE kyc_audit_log IS 'Audit trail for all KYC/KYB data changes - required for compliance';

-- Helper function to get KYC tier requirements
CREATE OR REPLACE FUNCTION get_kyc_tier_requirements(p_tier INTEGER)
RETURNS JSONB AS $$
BEGIN
  CASE p_tier
    WHEN 1 THEN
      RETURN jsonb_build_object(
        'tier', 1,
        'requirements', jsonb_build_array('phone_number', 'email', 'name'),
        'daily_deposit_limit', 300000,
        'daily_withdrawal_limit', 300000,
        'cumulative_balance_limit', 500000,
        'token_redemption_limit', 50000
      );
    WHEN 2 THEN
      RETURN jsonb_build_object(
        'tier', 2,
        'requirements', jsonb_build_array('all_1', 'bvn', 'address', 'id_verification'),
        'daily_deposit_limit', 5000000,
        'daily_withdrawal_limit', 5000000,
        'cumulative_balance_limit', 10000000,
        'token_redemption_limit', 5000000
      );
    WHEN 3 THEN
      RETURN jsonb_build_object(
        'tier', 3,
        'requirements', jsonb_build_array('all_1', 'enhanced_due_diligence', 'source_of_funds'),
        'daily_deposit_limit', NULL,
        'daily_withdrawal_limit', NULL,
        'cumulative_balance_limit', NULL,
        'token_redemption_limit', NULL
      );
    ELSE
      RETURN NULL;
  END CASE;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

COMMENT ON FUNCTION get_kyc_tier_requirements IS 'Returns KYC tier requirements and limits as JSONB';

-- =====================================================================================
-- POCKET POSTING FUNCTIONS
-- =====================================================================================
-- These functions handle the double-entry bookkeeping for pocket transactions.
-- All pocket operations are internal movements (wallet ↔ pocket), NO external KYC checks needed.
-- =====================================================================================

-- Helper function to get total pocket balance for a customer
CREATE OR REPLACE FUNCTION get_customer_total_pocket_balance(
  p_customer_id VARCHAR(36),
  p_currency VARCHAR(3) DEFAULT 'NGN'
) RETURNS DECIMAL(20,2) AS $$
DECLARE
  v_total_balance DECIMAL(20,2);
BEGIN
  -- Calculate total balance from latest ledger entries for all active pockets
  SELECT COALESCE(SUM(latest_balance.balance_after), 0)
  INTO v_total_balance
  FROM customer_pocket p
  LEFT JOIN LATERAL (
    SELECT balance_after
    FROM customer_pocket_ledger
    WHERE customer_pocket_id = p.id
    ORDER BY id DESC
    LIMIT 1
  ) latest_balance ON TRUE
  WHERE p.customer_id = p_customer_id
    AND p.currency = p_currency
    AND p.status = 'active'
    AND p.deleted_at IS NULL;

  RETURN COALESCE(v_total_balance, 0);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_customer_total_pocket_balance IS 'Returns total balance across all active pockets for a customer, calculated from ledger';

-- Note: post_pocket_funding and post_pocket_withdrawal functions have been removed.
-- These operations now use the rule-based posting approach via PostingRuleService
-- and the master post_journal_entry function.

-- Function to get pocket balance (calculated from ledger)
CREATE OR REPLACE FUNCTION get_pocket_balance(
  p_pocket_id BIGINT
) RETURNS DECIMAL(20,2) AS $$
DECLARE
  v_balance DECIMAL(20,2);
BEGIN
  -- Get balance from the latest ledger entry
  SELECT COALESCE(balance_after, 0)
  INTO v_balance
  FROM customer_pocket_ledger
  WHERE customer_pocket_id = p_pocket_id
  ORDER BY id DESC
  LIMIT 1;

  -- If no ledger entries exist, return 0
  RETURN COALESCE(v_balance, 0);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION get_pocket_balance IS 'Returns the current balance of a specific pocket calculated from ledger';

-- =====================================================
-- FINANCIAL REPORTING TABLES
-- =====================================================

-- Financial Report Table
CREATE TABLE financial_report (
    id BIGSERIAL PRIMARY KEY,
    reference VARCHAR(100) UNIQUE NOT NULL,
    report_type VARCHAR(50) NOT NULL CHECK (report_type IN ('balance_sheet', 'income_statement', 'trial_balance', 'cash_flow_statement', 'gl_detail_report', 'transaction_volume_report', 'gl_reconciliation', 'active_user_report', 'business_performance_report', 'geopay_transaction_report', 'fee_revenue_analysis', 'transaction_processing_time', 'failed_transaction_report', 'nostro_reconciliation', 'chart_of_accounts_hierarchy')),
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    format VARCHAR(20) DEFAULT 'pdf' CHECK (format IN ('pdf', 'excel')),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'generating', 'generated', 'failed')),
    file_url TEXT,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    requested_by VARCHAR(255),
    metadata JSONB,
    cbn_license_number VARCHAR(100),
    regulatory_category VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create indexes for financial_report
CREATE INDEX idx_financial_report_reference ON financial_report(reference);
CREATE INDEX idx_financial_report_type ON financial_report(report_type);
CREATE INDEX idx_financial_report_status ON financial_report(status);
CREATE INDEX idx_financial_report_country ON financial_report(country);
CREATE INDEX idx_financial_report_currency ON financial_report(currency);
CREATE INDEX idx_financial_report_dates ON financial_report(from_date, to_date);
CREATE INDEX idx_financial_report_requested_by ON financial_report(requested_by);

COMMENT ON TABLE financial_report IS 'Stores financial report generation requests and metadata';
COMMENT ON COLUMN financial_report.report_type IS 'Type of financial report: balance_sheet, income_statement, trial_balance, cash_flow_statement, gl_detail_report, transaction_volume_report, gl_reconciliation, active_user_report, business_performance_report, geopay_transaction_report, fee_revenue_analysis, transaction_processing_time, failed_transaction_report, nostro_reconciliation, chart_of_accounts_hierarchy';
COMMENT ON COLUMN financial_report.from_date IS 'Start date of the reporting period';
COMMENT ON COLUMN financial_report.to_date IS 'End date of the reporting period';
COMMENT ON COLUMN financial_report.status IS 'Report generation status: pending, generating, generated, failed';
COMMENT ON COLUMN financial_report.cbn_license_number IS 'CBN license number for regulatory compliance';
COMMENT ON COLUMN financial_report.regulatory_category IS 'Regulatory category: PSSP, PSB, MMO, etc.';
COMMENT ON COLUMN financial_report.requested_by IS 'User ID or email of the person who requested the report';

-- =====================================================
-- 24. FEE BATCH SYSTEM
-- =====================================================

-- Fee batch queue: individual fee margins queued for batch transfer
-- Batches are created by grouping items with the same batch_id
CREATE TABLE fee_batch_queue (
    id BIGSERIAL PRIMARY KEY,
    reference VARCHAR(255) NOT NULL,
    journal_entry_id BIGINT NOT NULL,
    gross_fee DECIMAL(20,2) NOT NULL,
    sponsor_fee DECIMAL(20,2) NOT NULL,
    net_fee DECIMAL(20,2) NOT NULL,
    batch_id VARCHAR(255),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'batched', 'transferred', 'failed')),
    attempts INTEGER DEFAULT 0,
    last_error TEXT,
    queued_at TIMESTAMPTZ DEFAULT NOW(),
    batched_at TIMESTAMPTZ,
    transferred_at TIMESTAMPTZ,
    sponsor_bank_instruction_id BIGINT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_fbq_transaction FOREIGN KEY (reference) REFERENCES transaction(reference),
    CONSTRAINT fk_fbq_journal_entry FOREIGN KEY (journal_entry_id) REFERENCES journal_entry(id),
    CONSTRAINT fk_fbq_instruction FOREIGN KEY (sponsor_bank_instruction_id) REFERENCES sponsor_instruction(id),
    CONSTRAINT chk_fbq_positive_amounts CHECK (gross_fee >= 0 AND sponsor_fee >= 0 AND net_fee >= 0),
    CONSTRAINT uq_fbq_transaction_journal UNIQUE (reference, journal_entry_id)
);

CREATE INDEX idx_fbq_reference ON fee_batch_queue(reference);
CREATE INDEX idx_fbq_status_created ON fee_batch_queue(status, created_at);
CREATE INDEX idx_fbq_batch_id ON fee_batch_queue(batch_id);
CREATE INDEX idx_fbq_queued_at ON fee_batch_queue(queued_at);
CREATE INDEX idx_fbq_sponsor_instruction_id ON fee_batch_queue(sponsor_bank_instruction_id);
CREATE INDEX idx_fbq_created_at ON fee_batch_queue(created_at);

CREATE TRIGGER trg_fbq_updated_at
    BEFORE UPDATE ON fee_batch_queue
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE fee_batch_queue IS 'Individual fee margins queued for batch transfer to operational account. Batches are created by grouping items with the same batch_id';
COMMENT ON COLUMN fee_batch_queue.gross_fee IS 'Total fee charged to customer';
COMMENT ON COLUMN fee_batch_queue.sponsor_fee IS 'Sponsor bank fee deducted';
COMMENT ON COLUMN fee_batch_queue.net_fee IS 'Net margin amount (gross_fee - sponsor_fee)';
COMMENT ON COLUMN fee_batch_queue.batch_id IS 'Groups items into batches for transfer';
COMMENT ON COLUMN fee_batch_queue.status IS 'Item status: pending (awaiting batch), processing (being processed), batched (grouped), transferred (sent to bank), failed (error)';

-- =====================================================
-- FEE CONFIGURATION (BANKING)
-- =====================================================
-- Used by banking/fee for transfer fees and other charge calculations.

CREATE OR REPLACE FUNCTION generate_ulid() RETURNS VARCHAR(26) AS $$
DECLARE
  alphabet TEXT := '0123456789ABCDEFGHJKMNPQRSTVWXYZ';
  epoch_ms BIGINT;
  ts_part TEXT := '';
  rand_part TEXT := '';
  i INT;
BEGIN
  epoch_ms := (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::BIGINT;
  FOR i IN 1..10 LOOP
    ts_part := substring(alphabet FROM ((epoch_ms % 32) + 1)::INT FOR 1) || ts_part;
    epoch_ms := epoch_ms / 32;
  END LOOP;
  FOR i IN 1..16 LOOP
    rand_part := substring(alphabet FROM (floor(random() * 32)::INT + 1) FOR 1) || rand_part;
  END LOOP;
  RETURN ts_part || rand_part;
END;
$$ LANGUAGE plpgsql VOLATILE;

CREATE TABLE fee_config (
    id VARCHAR(255) PRIMARY KEY,
    fee_type VARCHAR(50) NOT NULL,
    fee_name VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    calculation_method VARCHAR(20) NOT NULL CHECK (calculation_method IN ('static', 'percentage', 'tiered', 'formula')),
    static_amount DECIMAL(12,2),
    percentage_rate DECIMAL(5,4),
    minimum_fee DECIMAL(12,2),
    maximum_fee DECIMAL(12,2),
    formula_expression TEXT,
    tier_config JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    version INTEGER DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uq_fee_config_type_country UNIQUE (fee_type, country, currency)
);

CREATE TABLE fee_config_history (
    id BIGSERIAL PRIMARY KEY,
    fee_config_id VARCHAR(255) NOT NULL,
    fee_type VARCHAR(50) NOT NULL,
    fee_name VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3) DEFAULT 'NGN',
    calculation_method VARCHAR(20) NOT NULL,
    static_amount DECIMAL(12,2),
    percentage_rate DECIMAL(5,4),
    minimum_fee DECIMAL(12,2),
    maximum_fee DECIMAL(12,2),
    formula_expression TEXT,
    tier_config JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    version INTEGER NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_fch_fee_config FOREIGN KEY (fee_config_id) REFERENCES fee_config(id) ON DELETE CASCADE
);

CREATE INDEX idx_fee_config_type ON fee_config(fee_type);
CREATE INDEX idx_fee_config_country ON fee_config(country);
CREATE INDEX idx_fee_config_currency ON fee_config(currency);
CREATE INDEX idx_fee_config_active ON fee_config(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_fee_config_version ON fee_config(version);

CREATE INDEX idx_fch_config_id ON fee_config_history(fee_config_id);
CREATE INDEX idx_fch_type_country ON fee_config_history(fee_type, country, currency);
CREATE INDEX idx_fch_version ON fee_config_history(version);
CREATE INDEX idx_fch_created ON fee_config_history(created_at DESC);

CREATE TRIGGER trg_fee_config_updated_at
    BEFORE UPDATE ON fee_config
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE FUNCTION create_fee_config_history()
RETURNS TRIGGER AS $$
BEGIN
    NEW.version := OLD.version + 1;
    INSERT INTO fee_config_history (
        fee_config_id,
        fee_type,
        fee_name,
        country,
        currency,
        calculation_method,
        static_amount,
        percentage_rate,
        minimum_fee,
        maximum_fee,
        formula_expression,
        tier_config,
        is_active,
        description,
        version,
        metadata
    ) VALUES (
        OLD.id,
        OLD.fee_type,
        OLD.fee_name,
        OLD.country,
        OLD.currency,
        OLD.calculation_method,
        OLD.static_amount,
        OLD.percentage_rate,
        OLD.minimum_fee,
        OLD.maximum_fee,
        OLD.formula_expression,
        OLD.tier_config,
        OLD.is_active,
        OLD.description,
        OLD.version,
        jsonb_build_object(
            'changed_by', CURRENT_USER,
            'change_reason', 'Updated via fee_config table'
        )
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_fee_config_history
    BEFORE UPDATE ON fee_config
    FOR EACH ROW
    EXECUTE FUNCTION create_fee_config_history();

CREATE OR REPLACE FUNCTION create_fee_config_history_on_delete()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO fee_config_history (
        fee_config_id,
        fee_type,
        fee_name,
        country,
        currency,
        calculation_method,
        static_amount,
        percentage_rate,
        minimum_fee,
        maximum_fee,
        formula_expression,
        tier_config,
        is_active,
        description,
        version,
        metadata
    ) VALUES (
        OLD.id,
        OLD.fee_type,
        OLD.fee_name,
        OLD.country,
        OLD.currency,
        OLD.calculation_method,
        OLD.static_amount,
        OLD.percentage_rate,
        OLD.minimum_fee,
        OLD.maximum_fee,
        OLD.formula_expression,
        OLD.tier_config,
        FALSE,
        OLD.description,
        OLD.version,
        jsonb_build_object(
            'changed_by', CURRENT_USER,
            'change_reason', 'Deleted via fee_config table'
        )
    );
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_fee_config_history_delete
    AFTER DELETE ON fee_config
    FOR EACH ROW
    EXECUTE FUNCTION create_fee_config_history_on_delete();

CREATE OR REPLACE FUNCTION get_active_fee_config(
    p_fee_type VARCHAR(50),
    p_country VARCHAR(100),
    p_currency VARCHAR(3) DEFAULT 'NGN'
)
RETURNS TABLE (
    id VARCHAR(255),
    fee_type VARCHAR(50),
    fee_name VARCHAR(255),
    calculation_method VARCHAR(20),
    static_amount DECIMAL(12,2),
    percentage_rate DECIMAL(5,4),
    minimum_fee DECIMAL(12,2),
    maximum_fee DECIMAL(12,2),
    formula_expression TEXT,
    tier_config JSONB
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        fc.id,
        fc.fee_type,
        fc.fee_name,
        fc.calculation_method,
        fc.static_amount,
        fc.percentage_rate,
        fc.minimum_fee,
        fc.maximum_fee,
        fc.formula_expression,
        fc.tier_config
    FROM fee_config fc
    WHERE fc.fee_type = p_fee_type
        AND fc.country = p_country
        AND fc.currency = p_currency
        AND fc.is_active = TRUE
    ORDER BY fc.version DESC, fc.created_at DESC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

COMMENT ON TABLE fee_config IS 'Fee and charge configurations for transaction types (banking)';
COMMENT ON TABLE fee_config_history IS 'Historical records of all changes to fee configurations for audit and compliance';
COMMENT ON FUNCTION get_active_fee_config IS 'Retrieves the active fee configuration for a given fee type, country, and currency';
COMMENT ON FUNCTION create_fee_config_history IS 'Automatically creates history record and increments version when fee_config is updated';
COMMENT ON FUNCTION create_fee_config_history_on_delete IS 'Automatically creates history record when fee_config is deleted';

INSERT INTO fee_config (
    id,
    fee_type,
    fee_name,
    country,
    currency,
    calculation_method,
    static_amount,
    percentage_rate,
    minimum_fee,
    maximum_fee,
    formula_expression,
    tier_config,
    is_active,
    description
) VALUES
(
    generate_ulid(),
    'customer_outbound_transfer',
    'Customer Outbound Transfer Fee',
    'NG',
    'NGN',
    'static',
    10.00,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    TRUE,
    'Fee charged for customer wallet-to-wallet outbound transfers: 10 NGN flat for any amount'
),
(
    generate_ulid(),
    'business_inbound_transfer',
    'Business Inbound Transfer Fee',
    'NG',
    'NGN',
    'tiered',
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    jsonb_build_object(
        'tiers', jsonb_build_array(
            jsonb_build_object(
                'min_amount', 0,
                'max_amount', 20000,
                'fee_type', 'percentage',
                'percentage_rate', 0.005
            ),
            jsonb_build_object(
                'min_amount', 20000,
                'max_amount', NULL,
                'fee_type', 'static',
                'fee_amount', 100
            )
        )
    ),
    TRUE,
    'Fee charged on inbound transfers to business wallets via Geo Pay: 0.5% for amounts below ₦20,000, flat ₦100 for amounts above ₦20,000'
),
(
    generate_ulid(),
    'customer_inbound_transfer',
    'Customer Inbound Transfer Fee',
    'NG',
    'NGN',
    'static',
    0.00,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    TRUE,
    'Fee charged on inbound transfers to customer wallets. Set to 0 by default; update to enable.'
),
(
    generate_ulid(),
    'business_outbound_transfer',
    'Business Outbound Transfer Fee',
    'NG',
    'NGN',
    'tiered',
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    jsonb_build_object(
        'tiers', jsonb_build_array(
            jsonb_build_object(
                'min_amount', 0,
                'max_amount', 20000,
                'fee_type', 'percentage',
                'percentage_rate', 0.005
            ),
            jsonb_build_object(
                'min_amount', 20000,
                'max_amount', NULL,
                'fee_type', 'static',
                'fee_amount', 100
            )
        )
    ),
    TRUE,
    'Fee charged on outbound transfers from business wallets: 0.5% for amounts below ₦20,000, flat ₦100 for amounts above ₦20,000'
),
(
    generate_ulid(),
    'withdrawal',
    'Withdrawal Fee',
    'NG',
    'NGN',
    'percentage',
    NULL,
    0.005,
    NULL,
    NULL,
    NULL,
    NULL,
    TRUE,
    'Fee charged for withdrawal operations (moving funds from Promeys to external bank): 0.5% for any amount (both customer and business)'
),
(
    generate_ulid(),
    'geo_zone',
    'Geo Zone Fee',
    'NG',
    'NGN',
    'tiered',
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    jsonb_build_object(
        'unit', 'per_square_meter',
        'billing_cycle', 'monthly',
        'subscription_tiers', jsonb_build_array(
            jsonb_build_object(
                'tier', 'geo_basic',
                'label', 'Geo Basic',
                'description', 'Location-based payments only',
                'additional_fee', 0
            ),
            jsonb_build_object(
                'tier', 'geo_premium',
                'label', 'Geo Premium',
                'description', 'Everything in Basic + Inventory management (100 product cap), product-level sales tracking & stock alerts',
                'additional_fee', 10000
            ),
            jsonb_build_object(
                'tier', 'geo_exclusive',
                'label', 'Geo Exclusive',
                'description', 'Everything in Premium + Unlimited inventory, advanced analytics, priority support',
                'additional_fee', 30000
            )
        ),
        'zones', jsonb_build_array(
            jsonb_build_object(
                'zone', 'zone_1',
                'label', 'Ultra-Premium',
                'rate_per_square_meter', 2500,
                'currency', 'NGN',
                'areas', jsonb_build_array(
                    'Palms Mall',
                    'Eko Hotel',
                    'High-end Lekki',
                    'Premium commercial areas'
                ),
                'characteristics', 'Ultra-premium metro areas, highest foot traffic, most valuable customer detection'
            ),
            jsonb_build_object(
                'zone', 'zone_2',
                'label', 'Prime CBD',
                'rate_per_square_meter', 1200,
                'currency', 'NGN',
                'areas', jsonb_build_array(
                    'Lagos (VI, Ikoyi, Lekki Phase 1)',
                    'Abuja (CBD, Maitama, Asokoro)',
                    'Prime commercial districts'
                ),
                'characteristics', 'Prime CBD areas with high commercial activity and strong customer density'
            ),
            jsonb_build_object(
                'zone', 'zone_3',
                'label', 'Commercial',
                'rate_per_square_meter', 600,
                'currency', 'NGN',
                'areas', jsonb_build_array(
                    'Lagos (Yaba, Surulere, Ikeja, Maryland)',
                    'Lekki Market',
                    'Commercial corridors'
                ),
                'characteristics', 'Commercial areas with growing traffic and moderate customer density'
            ),
            jsonb_build_object(
                'zone', 'zone_4',
                'label', 'Suburban',
                'rate_per_square_meter', 250,
                'currency', 'NGN',
                'areas', jsonb_build_array(
                    'Lagos (Ajah, Festac, Egbeda)',
                    'Suburban commercial areas',
                    'Emerging commercial districts'
                ),
                'characteristics', 'Suburban areas with moderate commercial activity'
            ),
            jsonb_build_object(
                'zone', 'zone_5',
                'label', 'Emerging',
                'rate_per_square_meter', 120,
                'currency', 'NGN',
                'areas', jsonb_build_array(
                    'Outskirts',
                    'Developing areas',
                    'Low-density commercial locations'
                ),
                'characteristics', 'Affordable entry tier so businesses pay only for occupied space in emerging markets'
            )
        )
    ),
    TRUE,
    'Geo Pay subscription fee configuration using geographic pricing zones (pay only for occupied space). Zone rates: Zone 1 (₦2,500/m²), Zone 2 (₦1,200/m²), Zone 3 (₦600/m²), Zone 4 (₦250/m²), Zone 5 (₦120/m²). Subscription tiers: Geo Basic (zone rate only), Geo Premium (zone rate + ₦10,000/month), Geo Exclusive (zone rate + ₦30,000/month)'
),
(
    generate_ulid(),
    'stamp_duty',
    'NGN Electronic Money Transfer Stamp Duty',
    'NG',
    'NGN',
    'tiered',
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    jsonb_build_object(
        'tiers', jsonb_build_array(
            jsonb_build_object(
                'min_amount', 0,
                'max_amount', 9999.99,
                'fee_type', 'static',
                'fee_amount', 0,
                'percentage_rate', 0
            ),
            jsonb_build_object(
                'min_amount', 10000,
                'max_amount', NULL,
                'fee_type', 'static',
                'fee_amount', 50,
                'percentage_rate', 0
            )
        )
    ),
    TRUE,
    'Stamp duty on qualifying NGN outbound principals (wallet.transfer, Geo Pay, token redemption). Tiers: below ₦10,000 no charge; at or above ₦10,000 flat levy (default ₦50). Adjust tier_config to match regulation.'
)
ON CONFLICT (fee_type, country, currency) DO NOTHING;

-- =====================================================
-- END OF COMPREHENSIVE MIGRATION
-- =====================================================
