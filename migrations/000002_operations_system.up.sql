-- =====================================================
-- PROMEYS OPERATIONS SYSTEM - MIGRATION
-- =====================================================
-- Version: 2.0
-- Date: 2024-11-06
-- Description: Creates tables for operational services
--              These are NOT part of the Core Banking System
-- Dependencies: 001-core-banking-system.sql

-- =====================================================
-- 1. EXTENSIONS AND PREREQUISITES
-- =====================================================

-- Enable necessary extensions (if not already enabled)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
CREATE EXTENSION IF NOT EXISTS "pgcrypto"; -- For password hashing
CREATE EXTENSION IF NOT EXISTS "btree_gist"; -- Required for GiST indexes on btree data types
CREATE EXTENSION IF NOT EXISTS "pg_trgm"; -- For trigram indexes on text search
CREATE EXTENSION IF NOT EXISTS "vector"; -- pgvector for semantic business search

-- Generate ULID (26-char Crockford Base32, time-sortable). Used for plan, notification_template, polygon_pricing_config, system_log, and other seed IDs. fee_config lives in banking (000001).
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

-- =====================================================
-- 2. USER MANAGEMENT TABLES
-- =====================================================

CREATE TABLE admin (
    id VARCHAR(255) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    phone_number VARCHAR(50),
    last_login_at TIMESTAMPTZ,
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMPTZ,
    password_changed_at TIMESTAMPTZ,
    email_verified_at TIMESTAMPTZ,
    phone_verified_at TIMESTAMPTZ,
    email_verified_source VARCHAR(50) CHECK (email_verified_source IN ('kyc_bvn', 'kyc_nin', 'otp', 'link', 'manual')),
    phone_verified_source VARCHAR(50) CHECK (phone_verified_source IN ('kyc_bvn', 'kyc_nin', 'otp', 'manual')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

COMMENT ON COLUMN admin.email_verified_at IS 'Timestamp when email was verified via OTP, link, or admin process';
COMMENT ON COLUMN admin.email_verified_source IS 'Source of email verification: kyc_bvn, kyc_nin, otp, link, manual';

CREATE TABLE business_holding (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    address VARCHAR(500) NOT NULL,
    country VARCHAR(100) NOT NULL,
    registration_number VARCHAR(100),
    phone_number VARCHAR(50),
    email VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uq_business_holding_phone UNIQUE (phone_number),
    CONSTRAINT uq_business_holding_email UNIQUE (email)
);

CREATE TABLE business (
    id VARCHAR(255) PRIMARY KEY,
    external_id VARCHAR(255) UNIQUE,
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) UNIQUE NOT NULL,
    holding_id VARCHAR(255),
    address VARCHAR(500) NOT NULL,
    country VARCHAR(100) NOT NULL,
    location VARCHAR(255) NOT NULL,
    registration_number VARCHAR(100),
    rc_number VARCHAR(255), -- Argon2id hash of CAC/RC registration number for uniqueness checks (actual RC number encrypted in CBS kyb_data)
    phone_number VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'deleted')),
    kyb_level INTEGER CHECK (kyb_level IN (1, 2, 3)),
    category VARCHAR(64),
    zone VARCHAR(255),
    description TEXT,
    tags TEXT[] DEFAULT '{}',
    search_vector tsvector,
    embedding vector(1536),
    email_verified_at TIMESTAMPTZ,
    phone_verified_at TIMESTAMPTZ,
    email_verified_source VARCHAR(50) CHECK (email_verified_source IN ('kyb_cac', 'kyb_nin', 'otp', 'link', 'manual')),
    phone_verified_source VARCHAR(50) CHECK (phone_verified_source IN ('kyb_cac', 'kyb_nin', 'otp', 'manual')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uq_business_country_registration UNIQUE (country, registration_number),
    CONSTRAINT fk_business_holding FOREIGN KEY (holding_id) REFERENCES business_holding(id)
);

COMMENT ON COLUMN business.email_verified_at IS 'Timestamp when email was verified via OTP, link, or KYB process';
COMMENT ON COLUMN business.email_verified_source IS 'Source of email verification: kyb_cac, kyb_nin, otp, link, manual';
COMMENT ON COLUMN business.phone_verified_at IS 'Timestamp when phone was verified via OTP or KYB process';
COMMENT ON COLUMN business.phone_verified_source IS 'Source of phone verification: kyb_cac, kyb_nin, otp, manual';

CREATE TABLE customer (
    id VARCHAR(255) PRIMARY KEY,
    external_id VARCHAR(255),
    business_id VARCHAR(255),
    email VARCHAR(255),
    phone_number VARCHAR(50) UNIQUE NOT NULL,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    address VARCHAR(500),
    location VARCHAR(255),
    country VARCHAR(100) NOT NULL,
    bvn VARCHAR(255), -- Argon2id hash of BVN for uniqueness checks (actual BVN encrypted in CBS kyc_data)
    nin VARCHAR(255), -- Argon2id hash of NIN for uniqueness checks (actual NIN encrypted in CBS kyc_data)
    kyc_level INTEGER CHECK (kyc_level IN (1, 2, 3)),
    password VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'deleted')),
    email_verified_at TIMESTAMPTZ,
    phone_verified_at TIMESTAMPTZ,
    email_verified_source VARCHAR(50) CHECK (email_verified_source IN ('kyc_bvn', 'kyc_nin', 'otp', 'link', 'manual')),
    phone_verified_source VARCHAR(50) CHECK (phone_verified_source IN ('kyc_bvn', 'kyc_nin', 'otp', 'manual')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Foreign Keys
    CONSTRAINT fk_customer_business FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE SET NULL,
    
    -- Constraints
    -- external_id must be unique within a business context (composite unique)
    -- Allows multiple customers with same external_id if they belong to different businesses
    CONSTRAINT uq_customer_business_external UNIQUE (business_id, external_id)
);

COMMENT ON COLUMN customer.email_verified_at IS 'Timestamp when email was verified via OTP, link, or KYC process';
COMMENT ON COLUMN customer.email_verified_source IS 'Source of email verification: kyc_bvn, kyc_nin, otp, link, manual';
COMMENT ON COLUMN customer.phone_verified_at IS 'Timestamp when phone was verified via OTP or KYC process';
COMMENT ON COLUMN customer.phone_verified_source IS 'Source of phone verification: kyc_bvn, kyc_nin, otp, manual';

-- Indexes for user management
CREATE INDEX idx_admin_email ON admin(email);
CREATE INDEX idx_admin_is_active ON admin(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_admin_email_active ON admin(email, is_active);
CREATE INDEX idx_admin_locked_until ON admin(locked_until) WHERE locked_until IS NOT NULL;

-- Customer indexes
-- Partial index for email (nullable, unique when not null)
CREATE UNIQUE INDEX idx_customer_email_unique ON customer(email) WHERE email IS NOT NULL;
CREATE INDEX idx_customer_phone ON customer(phone_number);
CREATE INDEX idx_customer_status ON customer(status);
CREATE INDEX idx_customer_kyc_level ON customer(kyc_level);
CREATE INDEX idx_customer_country ON customer(country);
CREATE INDEX idx_customer_external_id ON customer(external_id) WHERE external_id IS NOT NULL;
CREATE INDEX idx_customer_business_id ON customer(business_id) WHERE business_id IS NOT NULL;
CREATE UNIQUE INDEX idx_customer_business_external_unique ON customer(business_id, external_id) WHERE business_id IS NOT NULL AND external_id IS NOT NULL;
-- Unique indexes for BVN and NIN hashes (for uniqueness checks at operations layer)
CREATE UNIQUE INDEX idx_customer_bvn ON customer(bvn) WHERE bvn IS NOT NULL;
CREATE UNIQUE INDEX idx_customer_nin ON customer(nin) WHERE nin IS NOT NULL;

-- Business holding indexes
CREATE INDEX idx_business_holding_name ON business_holding(name);
CREATE INDEX idx_business_holding_registration ON business_holding(registration_number);
CREATE INDEX idx_business_holding_country ON business_holding(country);

-- Business indexes
CREATE INDEX idx_business_external_id ON business(external_id) WHERE external_id IS NOT NULL;
-- Partial index for email (nullable, unique when not null)
CREATE UNIQUE INDEX idx_business_email_unique ON business(email) WHERE email IS NOT NULL;
CREATE INDEX idx_business_name ON business(name);
CREATE INDEX idx_business_registration_number ON business(registration_number);
CREATE INDEX idx_business_phone_number ON business(phone_number);
CREATE INDEX idx_business_status ON business(status);
CREATE INDEX idx_business_kyb_level ON business(kyb_level);
CREATE INDEX idx_business_country ON business(country);
CREATE INDEX idx_business_holding ON business(holding_id);
CREATE INDEX idx_business_category ON business(category);
-- Unique index for RC number hash (for uniqueness checks at operations layer)
CREATE UNIQUE INDEX idx_business_rc_number ON business(rc_number) WHERE rc_number IS NOT NULL;
CREATE INDEX idx_business_search_vector ON business USING GIN (search_vector);
CREATE INDEX idx_business_name_trgm ON business USING GIN (name gin_trgm_ops);
CREATE INDEX idx_business_description_trgm ON business USING GIN (description gin_trgm_ops);
CREATE INDEX idx_business_location_trgm ON business USING GIN (location gin_trgm_ops);
CREATE INDEX idx_business_tags ON business USING GIN (tags);
CREATE INDEX idx_business_embedding ON business USING hnsw (embedding vector_cosine_ops);

CREATE OR REPLACE FUNCTION update_business_search_vector()
RETURNS TRIGGER AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('english', coalesce(NEW.name, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(NEW.category, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(NEW.description, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(array_to_string(NEW.tags, ' '), '')), 'B') ||
        setweight(to_tsvector('english', coalesce(NEW.address, '')), 'C') ||
        setweight(to_tsvector('english', coalesce(NEW.location, '')), 'C');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_business_search_vector
    BEFORE INSERT OR UPDATE ON business
    FOR EACH ROW
    EXECUTE FUNCTION update_business_search_vector();

-- =====================================================
-- FEATURED / POPULAR BUSINESS DISCOVERY STRUCTURES
-- =====================================================

CREATE TABLE featured_business (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    business_name VARCHAR(255) NOT NULL,
    business_category VARCHAR(64),
    confidence_score DECIMAL(3,2) NOT NULL DEFAULT 0.90,
    thumbnail TEXT NOT NULL,
    display_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_featured_business_business FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE,
    CONSTRAINT uq_featured_business UNIQUE (business_id)
);

CREATE INDEX idx_featured_business_active
    ON featured_business (is_active, display_order, updated_at DESC);

CREATE TRIGGER trg_featured_business_updated_at
    BEFORE UPDATE ON featured_business
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TABLE popularity_log (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    customer_id VARCHAR(255),
    score NUMERIC(10,2) NOT NULL DEFAULT 1,
    source VARCHAR(32) NOT NULL DEFAULT 'near_you',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_popularity_log_business FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE,
    CONSTRAINT fk_popularity_log_customer FOREIGN KEY (customer_id) REFERENCES customer(id) ON DELETE SET NULL
);

CREATE INDEX idx_popularity_log_business ON popularity_log (business_id);
CREATE INDEX idx_popularity_log_created_at ON popularity_log (created_at);
CREATE INDEX idx_popularity_log_customer ON popularity_log (customer_id);

CREATE TABLE top_business (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    business_name VARCHAR(255) NOT NULL,
    business_category VARCHAR(64),
    confidence_score DECIMAL(3,2) NOT NULL DEFAULT 0.90,
    popularity_score NUMERIC(12,2) NOT NULL DEFAULT 0,
    rank INT NOT NULL DEFAULT 0,
    calculated_for DATE NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_top_business_business FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_top_business_unique_per_day
    ON top_business (calculated_for, business_id);

CREATE INDEX idx_top_business_rank
    ON top_business (calculated_for, rank);

CREATE TRIGGER trg_top_business_updated_at
    BEFORE UPDATE ON top_business
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 2.2. PRODUCT CATALOG
-- =====================================================

CREATE TABLE plan (
    id VARCHAR(255) PRIMARY KEY,
    code VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL,
    description TEXT,
    monthly_fee DECIMAL(12,2) NOT NULL,
    yearly_fee DECIMAL(12,2),
    currency VARCHAR(3) DEFAULT 'NGN',
    features JSONB DEFAULT '[]'::jsonb,
    metadata JSONB DEFAULT '{}'::jsonb,
    cta_text VARCHAR(50),
    cta_link VARCHAR(255),
    is_active BOOLEAN DEFAULT TRUE,
    display_order INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TRIGGER trg_plan_updated_at
    BEFORE UPDATE ON plan
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Seed Geo Pay plans
INSERT INTO plan (
    id,
    code,
    name,
    category,
    description,
    monthly_fee,
    yearly_fee,
    currency,
    features,
    metadata,
    cta_text,
    cta_link,
    is_active,
    display_order
) VALUES
(
    generate_ulid(),
    'geo_basic',
    'Geo Basic',
    'geopay',
    'Location-based payments only. Pay only for the space you occupy (zone rate × area). Perfect for businesses with one primary location.',
    0.00,
    0.00,
    'NGN',
    jsonb_build_array(
        'Location-based payments',
        'Can overlap with Geo Premium businesses',
        'Automatic payment reconciliation',
        'Zone-based pricing (pay only for occupied space)'
    ),
    jsonb_build_object(
        'daily_withdrawal_limit', 100000,
        'cycle_edit_limit', 2,
        'support', 'Email',
        'inventory_management', false,
        'product_tracking', false,
        'advanced_analytics', false
    ),
    'Subscribe',
    'plans/geo_basic/subscribe',
    TRUE,
    1
),
(
    generate_ulid(),
    'geo_premium',
    'Geo Premium',
    'geopay',
    'Everything in Basic plus inventory management (100 product cap), product-level sales tracking, and stock alerts. Zone rate + ₦10,000/month. Ideal for businesses tracking product sales.',
    10000.00,
    120000.00,
    'NGN',
    jsonb_build_array(
        'Everything in Geo Basic',
        'Inventory management (100 product cap)',
        'Product-level sales tracking',
        'Stock alerts & reorder insights',
        'Automatic inventory updates on sales'
    ),
    jsonb_build_object(
        'daily_withdrawal_limit', 500000,
        'daily_withdrawal_limit_max_kyb', 2000000,
        'cycle_edit_limit', 5,
        'support', 'Priority Chat',
        'inventory_management', true,
        'inventory_product_cap', 100,
        'product_tracking', true,
        'stock_alerts', true,
        'advanced_analytics', false
    ),
    'Subscribe',
    'plans/geo_premium/subscribe',
    TRUE,
    2
),
(
    generate_ulid(),
    'geo_exclusive',
    'Geo Exclusive',
    'geopay',
    'Everything in Premium plus unlimited inventory, advanced analytics, and priority support. Zone rate + ₦30,000/month. For established businesses requiring advanced features.',
    30000.00,
    360000.00,
    'NGN',
    jsonb_build_array(
        'Everything in Geo Premium',
        'Unlimited inventory',
        'Advanced analytics & insights',
        'Priority support with dedicated manager',
        'Custom reporting & exports'
    ),
    jsonb_build_object(
        'daily_withdrawal_limit', 'unlimited',
        'cycle_edit_limit', 'unlimited',
        'support', 'Dedicated Manager',
        'sla', '1-hour',
        'inventory_management', true,
        'inventory_product_cap', 'unlimited',
        'product_tracking', true,
        'stock_alerts', true,
        'advanced_analytics', true,
        'custom_reporting', true
    ),
    'Apply',
    'plans/geo_exclusive/apply',
    TRUE,
    3
)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    monthly_fee = EXCLUDED.monthly_fee,
    yearly_fee = EXCLUDED.yearly_fee,
    currency = EXCLUDED.currency,
    features = EXCLUDED.features,
    metadata = EXCLUDED.metadata,
    cta_text = EXCLUDED.cta_text,
    cta_link = EXCLUDED.cta_link,
    is_active = EXCLUDED.is_active,
    display_order = EXCLUDED.display_order,
    updated_at = NOW();

-- =====================================================

CREATE TABLE product (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    category VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    thumbnail VARCHAR(500),
    sku VARCHAR(100),
    unit VARCHAR(50),
    price DECIMAL(12,2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    country VARCHAR(2) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_product_business
        FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE
);

CREATE INDEX idx_product_business
    ON product (business_id);

CREATE INDEX idx_product_active
    ON product (business_id, is_active)
    WHERE is_active = TRUE;

CREATE INDEX idx_product_business_category_active
    ON product (business_id, category)
    WHERE is_active = TRUE;

CREATE TABLE product_movement (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    product_id VARCHAR(255) NOT NULL,
    reference VARCHAR(255),
    movement_type VARCHAR(20) NOT NULL CHECK (movement_type IN ('sale', 'restock', 'adjustment', 'refund')),
    quantity_change DECIMAL(12,3) NOT NULL,
    quantity_before DECIMAL(12,3) NOT NULL,
    quantity_after DECIMAL(12,3) NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    occurred_at TIMESTAMPTZ NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_product_movement_business
        FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE,
    CONSTRAINT fk_product_movement_product
        FOREIGN KEY (product_id) REFERENCES product(id) ON DELETE CASCADE
);

CREATE INDEX idx_product_movement_business
    ON product_movement (business_id, occurred_at DESC);

CREATE INDEX idx_product_movement_product
    ON product_movement (product_id, occurred_at DESC);

CREATE INDEX idx_product_movement_type
    ON product_movement (movement_type, occurred_at DESC);

CREATE TABLE sales_summary (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    summary_date DATE NOT NULL,
    total_sales_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_items_sold INTEGER NOT NULL DEFAULT 0,
    per_product_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_sales_summary_business
        FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE,
    CONSTRAINT uq_sales_summary_business_date
        UNIQUE (business_id, summary_date)
);

CREATE INDEX idx_sales_summary_business_date
    ON sales_summary (business_id, summary_date DESC);


-- Triggers
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function to hash password before insert/update
-- Uses bcrypt with configurable salt rounds (default 10)
CREATE OR REPLACE FUNCTION hash_password()
RETURNS TRIGGER AS $$
DECLARE
  v_salt_rounds INTEGER;
BEGIN
  -- Get salt rounds from session variable or use default (10)
  -- COALESCE handles the case when setting doesn't exist (returns NULL with missing_ok=true)
  v_salt_rounds := COALESCE(
    current_setting('app.password_salt_rounds', true)::INTEGER,
    10
  );

  -- Only hash if password is provided and not already hashed
  -- Bcrypt hashes start with $2a$, $2b$, or $2y$ and are 60 characters
  IF NEW.password IS NOT NULL AND NEW.password != '' THEN
    IF NEW.password NOT LIKE '$2%' OR LENGTH(NEW.password) < 60 THEN
      NEW.password := crypt(NEW.password, gen_salt('bf', v_salt_rounds));
    END IF;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function to compare password against stored hash
-- Returns true if password matches, false otherwise
-- Uses PostgreSQL's crypt() function which is compatible with bcrypt hashes
CREATE OR REPLACE FUNCTION compare_password(
  p_plaintext_password TEXT,
  p_stored_hash TEXT
)
RETURNS BOOLEAN AS $$
BEGIN
  -- If either parameter is null, return false
  IF p_plaintext_password IS NULL OR p_stored_hash IS NULL THEN
    RETURN FALSE;
  END IF;

  -- crypt() returns the stored hash if password matches, or a different hash if it doesn't
  -- So we compare the result with the stored hash
  -- This works because crypt(plaintext, hash) uses the salt from the hash
  RETURN crypt(p_plaintext_password, p_stored_hash) = p_stored_hash;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Comment
COMMENT ON FUNCTION compare_password IS 'Compares a plaintext password against a stored bcrypt hash. Returns true if they match, false otherwise. Can be called from application code via raw SQL queries.';

CREATE TRIGGER trg_admin_updated_at
    BEFORE UPDATE ON admin
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_admin_hash_password
    BEFORE INSERT OR UPDATE ON admin
    FOR EACH ROW
    EXECUTE FUNCTION hash_password();

CREATE TRIGGER trg_customer_updated_at
    BEFORE UPDATE ON customer
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Password hashing triggers
CREATE TRIGGER trg_customer_hash_password
    BEFORE INSERT OR UPDATE ON customer
    FOR EACH ROW
    EXECUTE FUNCTION hash_password();

CREATE TRIGGER trg_business_holding_updated_at
    BEFORE UPDATE ON business_holding
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_business_updated_at
    BEFORE UPDATE ON business
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Password hashing trigger for business
CREATE TRIGGER trg_business_hash_password
    BEFORE INSERT OR UPDATE ON business
    FOR EACH ROW
    EXECUTE FUNCTION hash_password();

CREATE TRIGGER trg_product_updated_at
    BEFORE UPDATE ON product
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_product_movement_updated_at
    BEFORE UPDATE ON product_movement
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_sales_summary_updated_at
    BEFORE UPDATE ON sales_summary
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- 2.1. SESSIONS TABLE
-- =====================================================

CREATE TABLE session (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255), -- Can be customer_id, business_id, or admin_id
    user_type VARCHAR(20) NOT NULL CHECK (user_type IN ('customer', 'business', 'admin')),
    device_id VARCHAR(255) NOT NULL,
    client_type VARCHAR(10) NOT NULL CHECK (client_type IN ('web', 'mobile')),
    access_token_jti VARCHAR(255) UNIQUE, -- JWT ID for access token
    refresh_token_jti VARCHAR(255) UNIQUE, -- JWT ID for refresh token
    ip_address VARCHAR(255),
    user_agent TEXT,
    device_info JSONB, -- Platform, OS version, app version for mobile
    is_active BOOLEAN DEFAULT TRUE,
    last_used_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_session_user ON session(user_id, user_type) WHERE is_active = TRUE;
CREATE INDEX idx_session_device ON session(device_id);
CREATE INDEX idx_session_access_jti ON session(access_token_jti) WHERE access_token_jti IS NOT NULL;
CREATE INDEX idx_session_refresh_jti ON session(refresh_token_jti) WHERE refresh_token_jti IS NOT NULL;
CREATE INDEX idx_session_active ON session(is_active, expires_at) WHERE is_active = TRUE;
CREATE INDEX idx_session_client_type ON session(client_type, user_type);

-- Triggers
CREATE TRIGGER trg_session_updated_at
    BEFORE UPDATE ON session
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE session IS 'User authentication sessions for tracking active logins';
COMMENT ON TABLE admin IS 'Administrator accounts';
COMMENT ON TABLE customer IS 'Customer accounts in operations system';
COMMENT ON TABLE business IS 'Business accounts in operations system';
COMMENT ON INDEX idx_customer_email_unique IS 'Partial unique index on email - allows multiple NULLs but enforces uniqueness for non-NULL values';
COMMENT ON INDEX idx_business_email_unique IS 'Partial unique index on email - allows multiple NULLs but enforces uniqueness for non-NULL values';

-- =====================================================
-- 2.2 AUTH VERIFICATION AND RECOVERY TABLES
-- =====================================================

-- Stores hashed tokens for email verification and password reset
CREATE TABLE auth_verification_token (
    id VARCHAR(255) PRIMARY KEY,
    token_hash VARCHAR(255) NOT NULL, -- Argon2id hash of the token (not the token itself)
    purpose VARCHAR(50) NOT NULL CHECK (purpose IN ('email_verification', 'password_reset')),
    user_id VARCHAR(255) NOT NULL,
    user_type VARCHAR(20) NOT NULL CHECK (user_type IN ('customer', 'business', 'admin')),
    email VARCHAR(255) NOT NULL, -- Email address the token was sent to
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ, -- When the token was used
    consumed_by_ip VARCHAR(255), -- IP address that consumed the token
    created_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT chk_token_not_expired CHECK (expires_at > created_at)
);

-- Indexes for auth_verification_token
CREATE INDEX idx_auth_token_hash ON auth_verification_token(token_hash);
CREATE INDEX idx_auth_token_user ON auth_verification_token(user_id, user_type);
CREATE INDEX idx_auth_token_purpose ON auth_verification_token(purpose);
CREATE INDEX idx_auth_token_expires ON auth_verification_token(expires_at) WHERE consumed_at IS NULL;
CREATE INDEX idx_auth_token_consumed ON auth_verification_token(consumed_at) WHERE consumed_at IS NOT NULL;

-- Comments
COMMENT ON TABLE auth_verification_token IS 'Stores hashed tokens for email verification and password reset flows';
COMMENT ON COLUMN auth_verification_token.token_hash IS 'Argon2id hash of the token - raw tokens are never stored';
COMMENT ON COLUMN auth_verification_token.consumed_at IS 'When the token was used; NULL means not yet consumed';

-- Stores OTP challenges for email and SMS verification
CREATE TABLE auth_otp_challenge (
    id VARCHAR(255) PRIMARY KEY,
    otp_hash VARCHAR(255) NOT NULL, -- Argon2id hash of the OTP code
    purpose VARCHAR(50) NOT NULL CHECK (purpose IN ('email_verification', 'password_reset', 'login_mfa')),
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('email', 'sms')),
    user_id VARCHAR(255) NOT NULL,
    user_type VARCHAR(20) NOT NULL CHECK (user_type IN ('customer', 'business', 'admin')),
    recipient VARCHAR(255) NOT NULL, -- Email or phone number the OTP was sent to
    attempts INTEGER DEFAULT 0, -- Number of verification attempts made
    max_attempts INTEGER NOT NULL DEFAULT 3, -- Maximum allowed attempts
    expires_at TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ, -- When the OTP was successfully verified
    created_at TIMESTAMPTZ DEFAULT NOW(),

    -- Constraints
    CONSTRAINT chk_otp_attempts CHECK (attempts >= 0 AND attempts <= max_attempts),
    CONSTRAINT chk_otp_not_expired CHECK (expires_at > created_at)
);

-- Indexes for auth_otp_challenge
CREATE INDEX idx_auth_otp_user ON auth_otp_challenge(user_id, user_type);
CREATE INDEX idx_auth_otp_purpose ON auth_otp_challenge(purpose);
CREATE INDEX idx_auth_otp_channel ON auth_otp_challenge(channel);
CREATE INDEX idx_auth_otp_expires ON auth_otp_challenge(expires_at) WHERE verified_at IS NULL;
CREATE INDEX idx_auth_otp_verified ON auth_otp_challenge(verified_at) WHERE verified_at IS NOT NULL;
CREATE INDEX idx_auth_otp_recipient ON auth_otp_challenge(recipient, created_at DESC);

-- Comments
COMMENT ON TABLE auth_otp_challenge IS 'Stores OTP challenges for email/SMS verification and password reset';
COMMENT ON COLUMN auth_otp_challenge.otp_hash IS 'Argon2id hash of the OTP code - raw codes are never stored';
COMMENT ON COLUMN auth_otp_challenge.attempts IS 'Number of failed verification attempts';
COMMENT ON COLUMN auth_otp_challenge.max_attempts IS 'Maximum allowed attempts before the OTP is invalidated';
COMMENT ON COLUMN auth_otp_challenge.verified_at IS 'When the OTP was successfully verified; NULL means not yet verified';

-- =====================================================
-- 3. WALLET MANAGEMENT TABLES
-- =====================================================

-- NOTE: Wallet tables (customer_wallet, business_wallet) are managed by Core Banking System
-- Operations system references them via foreign keys but doesn't create them

CREATE TABLE mandate (
    id VARCHAR(255) PRIMARY KEY,
    funding_method_id VARCHAR(36) NOT NULL REFERENCES funding_method(id) ON DELETE CASCADE,
    customer_id VARCHAR(255),
    business_id VARCHAR(255),
    bank_account_number VARCHAR(50),
    bank_code VARCHAR(10),
    authorization_code VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Foreign Keys
    CONSTRAINT fk_mandate_customer FOREIGN KEY (customer_id) REFERENCES customer(id) ON DELETE CASCADE,
    CONSTRAINT fk_mandate_business FOREIGN KEY (business_id) REFERENCES business(id) ON DELETE CASCADE,
    
    -- Constraints
    CONSTRAINT chk_mandate_owner CHECK (
        (customer_id IS NOT NULL AND business_id IS NULL) OR
        (customer_id IS NULL AND business_id IS NOT NULL)
    )
);

-- Indexes
CREATE INDEX idx_mandate_funding_method ON mandate(funding_method_id);
CREATE UNIQUE INDEX idx_mandate_funding_method_active ON mandate(funding_method_id) WHERE status = 'active';
CREATE INDEX idx_mandate_customer ON mandate(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_mandate_business ON mandate(business_id) WHERE business_id IS NOT NULL;
CREATE INDEX idx_mandate_country ON mandate(country);
CREATE INDEX idx_mandate_authorization_code ON mandate(authorization_code);

-- Triggers
CREATE TRIGGER trg_mandate_updated_at
    BEFORE UPDATE ON mandate
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE mandate IS 'Authorization to use a funding method (bank mandate, card token, provider ref)';

-- =====================================================
-- 4. TOKEN AND TRANSACTION TABLES
-- =====================================================

CREATE TABLE token (
    id VARCHAR(255) PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    sender_id VARCHAR(255) NOT NULL,
    sender_wallet_id BIGINT NOT NULL,
    sender_type VARCHAR(20) DEFAULT 'individual' CHECK (sender_type IN ('individual', 'business')),
    recipient_id VARCHAR(255),
    recipient_wallet_id BIGINT,
    country VARCHAR(100) NOT NULL,
    currency VARCHAR(3),
    conditional BOOLEAN DEFAULT TRUE,
    directed BOOLEAN DEFAULT FALSE,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'expired', 'cancelled', 'redeemed', 'revoked')),
    lien_reference VARCHAR(100),
    lien_status VARCHAR(20),
    lien_released_at TIMESTAMPTZ,
    approved_at TIMESTAMPTZ,
    transaction_reference VARCHAR(255),
    qr_image_url VARCHAR(500),
    expires_at TIMESTAMPTZ NOT NULL,
    reference VARCHAR(255) NOT NULL,
    consumer_reference VARCHAR(255),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- NOTE: wallet references point to CBS tables (customer_wallet, business_wallet)
    CONSTRAINT chk_token_amount_positive CHECK (amount > 0)
);

-- NOTE: Transaction and Withdrawal tables are managed by Core Banking System
-- Operations system references transaction and sponsor_instruction from CBS


-- Indexes
CREATE INDEX idx_token_code ON token(code);
CREATE INDEX idx_token_sender ON token(sender_id);
CREATE INDEX idx_token_sender_wallet ON token(sender_wallet_id);
CREATE INDEX idx_token_recipient ON token(recipient_id);
CREATE INDEX idx_token_country ON token(country);
CREATE INDEX idx_token_reference ON token(reference);
CREATE INDEX idx_token_consumer_reference ON token(consumer_reference) WHERE consumer_reference IS NOT NULL;
CREATE INDEX idx_token_lien_reference ON token(lien_reference) WHERE lien_reference IS NOT NULL;
CREATE INDEX idx_token_status_lien ON token(status, lien_status) WHERE lien_reference IS NOT NULL;

-- Comments
COMMENT ON TABLE token IS 'Payment tokens for money transfer';
COMMENT ON COLUMN token.conditional IS 'If false, recipient can redeem without sender approval';
COMMENT ON COLUMN token.directed IS 'If true, only the specified recipient_id can redeem the token';
COMMENT ON COLUMN token.reference IS 'Client reference; used when creating transaction on redemption';
COMMENT ON COLUMN token.consumer_reference IS 'Third-party reference (e.g. merchant order ID)';
COMMENT ON COLUMN token.lien_reference IS 'Reference to the wallet lien that holds the token funds';
COMMENT ON COLUMN token.lien_status IS 'Status of the associated lien: active, released, expired, cancelled, or consumed';
COMMENT ON COLUMN token.lien_released_at IS 'Timestamp when the lien was released/consumed';
-- NOTE: Transaction records are in CBS (transaction table)



-- NOTE: Withdrawal and partner bank instruction functionality is in CBS

-- =====================================================
-- 6. GEOPAY POLYGON TABLES
-- =====================================================

CREATE TABLE polygon (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    geometry GEOMETRY(POLYGON, 4326) NOT NULL,
    name VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    area_square_meters DECIMAL(12,2) NOT NULL,
    max_area_square_meters DECIMAL(12,2),
    parent_id VARCHAR(255),
    last_approved_edit_at TIMESTAMPTZ,
    allow_overlaps BOOLEAN DEFAULT TRUE,
    physically_verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    verified_by VARCHAR(255),
    verification_notes TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE polygon_history (
    id VARCHAR(255) PRIMARY KEY,
    polygon_id VARCHAR(255) NOT NULL,
    area_square_meters DECIMAL(12,2) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- polygon_overlap_history table removed - no longer needed with new points system

CREATE TABLE polygon_approval (
    id VARCHAR(255) PRIMARY KEY,
    polygon_id VARCHAR(255) NOT NULL,
    business_id VARCHAR(255) NOT NULL,
    requested_geometry GEOMETRY(POLYGON, 4326) NOT NULL,
    country VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    sla_deadline TIMESTAMPTZ NOT NULL,
    approved_at TIMESTAMPTZ,
    approved_by VARCHAR(255),
    rejection_reason TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE joint (
    id VARCHAR(255) PRIMARY KEY,
    code VARCHAR(255) NOT NULL UNIQUE,
    parent_id VARCHAR(255) NOT NULL,
    child_id VARCHAR(255),
    used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE polygon_pricing_config (
    id VARCHAR(255) PRIMARY KEY,
    tier_name VARCHAR(50) NOT NULL,
    country VARCHAR(100) NOT NULL,
    price_per_square_meter DECIMAL(12,2) NOT NULL,
    minimum_area_square_meters DECIMAL(12,2) NOT NULL,
    maximum_area_square_meters DECIMAL(12,2),
    minimum_monthly_fee DECIMAL(12,2),
    maximum_monthly_fee DECIMAL(12,2),
    effective_from TIMESTAMPTZ NOT NULL,
    effective_to TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE polygon_verification (
    id VARCHAR(255) PRIMARY KEY,
    polygon_id VARCHAR(255) NOT NULL,
    verified_by VARCHAR(255) NOT NULL,
    verification_notes TEXT,
    gps_coordinates JSONB,
    photos JSONB,
    property_matches_polygon BOOLEAN DEFAULT FALSE,
    discrepancy_meters DECIMAL(8,2),
    verification_status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE polygon_verification_request (
    id VARCHAR(255) PRIMARY KEY,
    polygon_id VARCHAR(255) NOT NULL,
    business_id VARCHAR(255) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    preferred_date TIMESTAMPTZ,
    contact_phone VARCHAR(50) NOT NULL,
    additional_notes TEXT,
    assigned_agent_id VARCHAR(255),
    scheduled_at TIMESTAMPTZ,
    estimated_processing_time VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_polygon_business ON polygon(business_id);
CREATE INDEX idx_polygon_verified_by ON polygon(verified_by);
CREATE INDEX idx_polygon_country ON polygon(country);
CREATE INDEX idx_polygon_geometry ON polygon USING GIST(geometry);
CREATE INDEX idx_polygon_parent ON polygon(parent_id);
CREATE INDEX idx_polygon_pricing_config_active ON polygon_pricing_config(is_active);
CREATE INDEX idx_polygon_pricing_config_country ON polygon_pricing_config(country);
CREATE INDEX idx_polygon_verification_polygon ON polygon_verification(polygon_id);
CREATE INDEX idx_polygon_verification_verified_by ON polygon_verification(verified_by);
CREATE INDEX idx_polygon_verification_request_polygon ON polygon_verification_request(polygon_id);
CREATE INDEX idx_polygon_verification_request_business ON polygon_verification_request(business_id);
CREATE INDEX idx_polygon_verification_request_agent ON polygon_verification_request(assigned_agent_id);
CREATE INDEX idx_polygon_approval_polygon ON polygon_approval(polygon_id);
CREATE INDEX idx_polygon_approval_business ON polygon_approval(business_id);
CREATE INDEX idx_polygon_approval_status ON polygon_approval(status);
CREATE INDEX idx_polygon_approval_approved_by ON polygon_approval(approved_by);
CREATE INDEX idx_joint_code ON joint(code);
CREATE INDEX idx_joint_parent ON joint(parent_id);
CREATE INDEX idx_joint_child ON joint(child_id);

-- Triggers
CREATE TRIGGER trg_polygon_updated_at
    BEFORE UPDATE ON polygon
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_polygon_pricing_config_updated_at
    BEFORE UPDATE ON polygon_pricing_config
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_polygon_verification_updated_at
    BEFORE UPDATE ON polygon_verification
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_polygon_verification_request_updated_at
    BEFORE UPDATE ON polygon_verification_request
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_polygon_approval_updated_at
    BEFORE UPDATE ON polygon_approval
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_joint_updated_at
    BEFORE UPDATE ON joint
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- GEOPAY POLYGON FUNCTIONS
-- =====================================================

-- Function to calculate polygon area in square meters
CREATE OR REPLACE FUNCTION calculate_polygon_area(p_geometry GEOMETRY)
RETURNS DECIMAL(12,2) AS $$
BEGIN
    -- Calculate area using PostGIS ST_Area with geography conversion for accuracy
    -- Cast to numeric first, then round, then cast to DECIMAL
    RETURN ROUND(ST_Area(p_geometry::geography)::numeric, 2)::DECIMAL(12,2);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to detect polygon overlaps and calculate intersection
CREATE OR REPLACE FUNCTION detect_polygon_overlaps(
    p_new_polygon_id VARCHAR(255),
    p_new_geometry GEOMETRY,
    p_business_id VARCHAR(255)
)
RETURNS TABLE (
    overlapping_polygon_id VARCHAR(255),
    overlapping_business_id VARCHAR(255),
    intersection_area DECIMAL(12,2),
    intersection_geometry GEOMETRY
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        p.id,
        p.business_id,
        ROUND(ST_Area(ST_Intersection(p.geometry, p_new_geometry)::geography)::numeric, 2)::DECIMAL(12,2),
        ST_Intersection(p.geometry, p_new_geometry)
    FROM polygon p
    WHERE p.id != p_new_polygon_id  -- Exclude self
        AND p.business_id != p_business_id  -- Exclude same business polygons
        AND p.is_active = TRUE
        AND p.allow_overlaps = TRUE
        AND ST_Intersects(p.geometry, p_new_geometry)
        AND ST_Area(ST_Intersection(p.geometry, p_new_geometry)::geography) > 1; -- Minimum 1 sq meter overlap
END;
$$ LANGUAGE plpgsql;

-- Function to find businesses at a specific location
CREATE OR REPLACE FUNCTION find_businesses_at_location(
    p_latitude DECIMAL(10,8),
    p_longitude DECIMAL(11,8)
)
RETURNS TABLE (
    business_id VARCHAR(255),
    business_name VARCHAR(255),
    polygon_id VARCHAR(255),
    polygon_name VARCHAR(255),
    business_category VARCHAR(64),
    confidence_score DECIMAL(3,2)
) AS $$
DECLARE
    v_point GEOMETRY;
BEGIN
    -- Create point from coordinates
    v_point := ST_SetSRID(ST_MakePoint(p_longitude, p_latitude), 4326);

    RETURN QUERY
    SELECT
        b.id,
        b.name,
        p.id,
        p.name,
        b.category,
        -- Confidence based on polygon area (smaller polygons = higher confidence)
        CASE
            WHEN p.area_square_meters <= 100 THEN 1.00
            WHEN p.area_square_meters <= 500 THEN 0.95
            WHEN p.area_square_meters <= 2000 THEN 0.85
            WHEN p.area_square_meters <= 10000 THEN 0.75
            ELSE 0.60
        END::DECIMAL(3,2)
    FROM polygon p
    JOIN business b ON b.id = p.business_id
    WHERE p.is_active = TRUE
        AND b.status = 'active'
        AND ST_Contains(p.geometry, v_point)
    ORDER BY p.area_square_meters ASC, b.name ASC;
END;
$$ LANGUAGE plpgsql;

-- Hybrid search: BM25 (tsvector) + optional semantic (pgvector) + trigram, merged with RRF
CREATE OR REPLACE FUNCTION search_businesses(
    p_query TEXT,
    p_query_embedding vector(1536) DEFAULT NULL,
    p_location TEXT DEFAULT NULL,
    p_category VARCHAR(64) DEFAULT NULL,
    p_limit INTEGER DEFAULT 20,
    p_offset INTEGER DEFAULT 0
)
RETURNS TABLE (
    business_id VARCHAR(255),
    business_name VARCHAR(255),
    business_category VARCHAR(64),
    business_description TEXT,
    business_address VARCHAR(500),
    business_location VARCHAR(255),
    business_tags TEXT[],
    bm25_rank BIGINT,
    semantic_rank BIGINT,
    trigram_rank BIGINT,
    rrf_score DOUBLE PRECISION,
    total_count BIGINT
) AS $$
BEGIN
    RETURN QUERY
    WITH eff AS (
        SELECT trim(both ' ' FROM (coalesce(p_query, '') || ' ' || coalesce(p_location, ''))) AS q
    ),
    bm25_ranked AS (
        SELECT b.id,
            ROW_NUMBER() OVER (
                ORDER BY ts_rank_cd(b.search_vector, plainto_tsquery('english', (SELECT q FROM eff))) DESC NULLS LAST
            ) AS rnk
        FROM business b
        WHERE (SELECT length(q) FROM eff) > 0
          AND b.status = 'active'
          AND (p_category IS NULL OR b.category = p_category)
          AND b.search_vector @@ plainto_tsquery('english', (SELECT q FROM eff))
    ),
    semantic_ranked AS (
        SELECT s.id, s.rnk FROM (
            SELECT b.id,
                ROW_NUMBER() OVER (ORDER BY b.embedding <=> p_query_embedding) AS rnk
            FROM business b
            WHERE p_query_embedding IS NOT NULL
              AND b.embedding IS NOT NULL
              AND b.status = 'active'
              AND (p_category IS NULL OR b.category = p_category)
        ) s
        WHERE s.rnk <= 500
    ),
    trigram_ranked AS (
        SELECT b.id,
            ROW_NUMBER() OVER (
                ORDER BY GREATEST(
                    similarity(b.name, (SELECT q FROM eff)),
                    similarity(coalesce(b.description, ''), (SELECT q FROM eff)),
                    similarity(coalesce(b.location, ''), (SELECT q FROM eff)),
                    similarity(coalesce(b.address, ''), (SELECT q FROM eff))
                ) DESC
            ) AS rnk
        FROM business b
        WHERE (SELECT length(q) FROM eff) > 0
          AND b.status = 'active'
          AND (p_category IS NULL OR b.category = p_category)
          AND (
            b.name % (SELECT q FROM eff)
            OR coalesce(b.description, '') % (SELECT q FROM eff)
            OR coalesce(b.location, '') % (SELECT q FROM eff)
            OR coalesce(b.address, '') % (SELECT q FROM eff)
          )
    ),
    all_ids AS (
        SELECT id FROM bm25_ranked
        UNION
        SELECT id FROM semantic_ranked
        UNION
        SELECT id FROM trigram_ranked
    ),
    scored AS (
        SELECT
            a.id,
            br.rnk AS bm25_rnk,
            sr.rnk AS sem_rnk,
            tr.rnk AS tri_rnk,
            (
                coalesce((CASE WHEN p_query_embedding IS NOT NULL THEN 0.6 ELSE 0.857 END) / (60 + br.rnk), 0)::double precision
                + coalesce((CASE WHEN p_query_embedding IS NOT NULL THEN 0.3 ELSE 0 END) / (60 + sr.rnk), 0)::double precision
                + coalesce((CASE WHEN p_query_embedding IS NOT NULL THEN 0.1 ELSE 0.143 END) / (60 + tr.rnk), 0)::double precision
            ) AS rrf
        FROM all_ids a
        LEFT JOIN bm25_ranked br ON br.id = a.id
        LEFT JOIN semantic_ranked sr ON sr.id = a.id
        LEFT JOIN trigram_ranked tr ON tr.id = a.id
    )
    SELECT
        b.id,
        b.name,
        b.category,
        b.description,
        b.address,
        b.location,
        b.tags,
        sc.bm25_rnk::bigint,
        CASE WHEN p_query_embedding IS NOT NULL THEN sc.sem_rnk::bigint ELSE NULL::bigint END,
        sc.tri_rnk::bigint,
        sc.rrf,
        COUNT(*) OVER ()::bigint
    FROM scored sc
    JOIN business b ON b.id = sc.id
    ORDER BY sc.rrf DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql STABLE;

COMMENT ON FUNCTION search_businesses IS 'Hybrid BM25 + optional semantic (pgvector) + trigram search with reciprocal rank fusion';

-- Function to calculate effective polygon area (placeholder for future overlap adjustments)
CREATE OR REPLACE FUNCTION calculate_effective_polygon_area(
    p_polygon_id VARCHAR(255)
)
RETURNS DECIMAL(12,2) AS $$
DECLARE
    v_total_area DECIMAL(12,2);
BEGIN
    SELECT area_square_meters INTO v_total_area
    FROM polygon
    WHERE id = p_polygon_id;

    IF v_total_area IS NULL THEN
        RAISE EXCEPTION 'Polygon % not found', p_polygon_id;
    END IF;

    RETURN v_total_area;
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- BUSINESS LOGIC FUNCTIONS (PRICING & OVERLAPS)
-- =====================================================

-- Function to get pricing tier for a given area
CREATE OR REPLACE FUNCTION get_pricing_tier_for_area(
    p_area DECIMAL(12,2),
    p_country VARCHAR(100)
)
RETURNS TABLE (
    tier_id VARCHAR(255),
    tier_name VARCHAR(50),
    price_per_square_meter DECIMAL(12,2),
    min_area DECIMAL(12,2),
    max_area DECIMAL(12,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        pc.id,
        pc.tier_name,
        pc.price_per_square_meter,
        pc.minimum_area_square_meters,
        pc.maximum_area_square_meters
    FROM polygon_pricing_config pc
    WHERE pc.is_active = TRUE
        AND pc.country = p_country
        AND pc.effective_from <= NOW()
        AND (pc.effective_to IS NULL OR pc.effective_to > NOW())
        AND pc.minimum_area_square_meters <= p_area
        AND (pc.maximum_area_square_meters IS NULL OR pc.maximum_area_square_meters >= p_area)
    ORDER BY pc.minimum_area_square_meters DESC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Function to calculate monthly fee for polygon
CREATE OR REPLACE FUNCTION calculate_polygon_monthly_fee(
    p_polygon_id VARCHAR(255)
)
RETURNS TABLE (
    base_fee DECIMAL(12,2),
    effective_area DECIMAL(12,2),
    adjusted_fee DECIMAL(12,2),
    overlap_discount DECIMAL(12,2),
    tier_used VARCHAR(50)
) AS $$
DECLARE
    v_polygon RECORD;
    v_tier RECORD;
    v_effective_area DECIMAL(12,2);
    v_base_fee DECIMAL(12,2);
    v_adjusted_fee DECIMAL(12,2);
    v_overlap_discount DECIMAL(12,2);
BEGIN
    -- Get polygon details
    SELECT * INTO v_polygon FROM polygon WHERE id = p_polygon_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Polygon % not found', p_polygon_id;
    END IF;

    -- Calculate effective area after overlaps
    SELECT calculate_effective_polygon_area(p_polygon_id) INTO v_effective_area;

    -- Get pricing tier for effective area
    SELECT * INTO v_tier FROM get_pricing_tier_for_area(v_effective_area, v_polygon.country);

    IF NOT FOUND THEN
        RAISE EXCEPTION 'No pricing tier found for area % in country %', v_effective_area, v_polygon.country;
    END IF;

    -- Calculate base fee
    v_base_fee := v_polygon.area_square_meters * v_tier.price_per_square_meter;

    -- Calculate adjusted fee
    v_adjusted_fee := v_effective_area * v_tier.price_per_square_meter;

    -- Calculate overlap discount
    v_overlap_discount := v_base_fee - v_adjusted_fee;

    -- Apply minimum fee if specified
    IF v_tier.min_area IS NOT NULL THEN
        v_adjusted_fee := GREATEST(v_adjusted_fee, v_tier.min_area * v_tier.price_per_square_meter);
    END IF;

    RETURN QUERY SELECT v_base_fee, v_effective_area, v_adjusted_fee, v_overlap_discount, v_tier.tier_name;
END;
$$ LANGUAGE plpgsql;

-- log_polygon_overlap_history function removed - no longer needed with new points system

-- =====================================================
-- 7. SUBSCRIPTION TABLES
-- =====================================================

CREATE TABLE subscription (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    feature VARCHAR(50),
    polygon_id VARCHAR(255),
    pricing_tier_id VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    base_monthly_fee DECIMAL(12,2) NOT NULL,
    billing_cycle VARCHAR(20) NOT NULL,
    billing_cycle_start TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    next_billing_date TIMESTAMPTZ NOT NULL,
    last_billed_at TIMESTAMPTZ,
    points_balance DECIMAL(12,2) DEFAULT 0,
    points_converted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_subscription_business ON subscription(business_id);
CREATE INDEX idx_subscription_polygon ON subscription(polygon_id);
CREATE INDEX idx_subscription_tier ON subscription(pricing_tier_id);

-- Triggers
CREATE TRIGGER trg_subscription_updated_at
    BEFORE UPDATE ON subscription
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE subscription IS 'Subscription records including Geo Pay';

CREATE TABLE invoice (
    id VARCHAR(255) PRIMARY KEY,
    business_id VARCHAR(255) NOT NULL,
    type VARCHAR(30) DEFAULT 'subscription' NOT NULL,
    subscription_id VARCHAR(255),
    status VARCHAR(30) DEFAULT 'pending',
    billing_period_start TIMESTAMPTZ NOT NULL,
    billing_period_end TIMESTAMPTZ NOT NULL,
    amount_due DECIMAL(12,2) NOT NULL,
    amount_paid DECIMAL(12,2) DEFAULT 0 NOT NULL,
    amount_unpaid DECIMAL(12,2) DEFAULT 0 NOT NULL,
    url TEXT NOT NULL,
    currency VARCHAR(5) DEFAULT 'NGN',
    due_at TIMESTAMPTZ NOT NULL,
    paid_at TIMESTAMPTZ,
    last_payment_attempt_at TIMESTAMPTZ,
    last_payment_at TIMESTAMPTZ,
    payment_attempts INTEGER DEFAULT 0 NOT NULL,
    escalated_at TIMESTAMPTZ,
    -- NOTE: Removed withdrawal_journal_entry_id - CBS boundary violation
    -- Payment tracking should be done through CBS transaction references in metadata
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Check constraints for partial payment tracking
    CONSTRAINT chk_invoice_amounts CHECK (
        amount_paid >= 0 AND
        amount_unpaid >= 0 AND
        amount_paid + amount_unpaid = amount_due
    ),
    CONSTRAINT chk_invoice_payment_consistency CHECK (
        (status = 'paid' AND amount_unpaid = 0 AND paid_at IS NOT NULL) OR
        (status = 'partially_paid' AND amount_unpaid > 0 AND amount_paid > 0) OR
        (status = 'pending' AND amount_paid = 0 AND amount_unpaid = amount_due) OR
        (status = 'in_collections' AND amount_unpaid > 0)
    )
);

CREATE INDEX idx_invoice_business ON invoice(business_id);
CREATE INDEX idx_invoice_type ON invoice(type);
CREATE INDEX idx_invoice_subscription ON invoice(subscription_id);
CREATE INDEX idx_invoice_status ON invoice(status);
CREATE INDEX idx_invoice_outstanding
  ON invoice(business_id, amount_unpaid)
  WHERE amount_unpaid > 0;

CREATE TRIGGER trg_invoice_updated_at
    BEFORE UPDATE ON invoice
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE invoice IS 'Invoices generated at the end of each billing cycle with partial payment tracking';

-- Comments
COMMENT ON FUNCTION calculate_polygon_area IS 'Calculates polygon area in square meters using PostGIS geography';
COMMENT ON FUNCTION detect_polygon_overlaps IS 'Detects overlapping polygons and calculates intersection areas';
COMMENT ON FUNCTION find_businesses_at_location IS 'Finds businesses at given GPS coordinates with confidence scores and category metadata';
COMMENT ON FUNCTION calculate_effective_polygon_area IS 'Returns polygon area for subscription calculations';
COMMENT ON FUNCTION get_pricing_tier_for_area IS 'Gets the appropriate pricing tier for a given polygon area';
COMMENT ON FUNCTION calculate_polygon_monthly_fee IS 'Calculates baseline monthly subscription fee for a polygon';

-- =====================================================
-- AUTO-CALCULATION TRIGGERS
-- =====================================================

-- Trigger to auto-calculate polygon area when geometry changes
CREATE OR REPLACE FUNCTION auto_calculate_polygon_area()
RETURNS TRIGGER AS $$
BEGIN
    -- Calculate area when geometry is inserted or updated
    IF TG_OP = 'INSERT' OR (TG_OP = 'UPDATE' AND NEW.geometry IS DISTINCT FROM OLD.geometry) THEN
        NEW.area_square_meters := calculate_polygon_area(NEW.geometry);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_polygon_auto_calculate_area
    BEFORE INSERT OR UPDATE ON polygon
    FOR EACH ROW
    EXECUTE FUNCTION auto_calculate_polygon_area();

-- auto_detect_polygon_overlaps function and trigger removed - no longer needed with new points system

-- NOTE: Wallet balance management is handled by Core Banking System

-- Comments
COMMENT ON FUNCTION auto_calculate_polygon_area IS 'Automatically calculates polygon area when geometry changes';
-- NOTE: Wallet management functions are in Core Banking System

-- =====================================================
-- SECURITY AND VALIDATION ENHANCEMENTS
-- =====================================================

-- Token security function to validate token format and expiry
CREATE OR REPLACE FUNCTION validate_token_security(
    p_token_code VARCHAR(50)
)
RETURNS BOOLEAN AS $$
BEGIN
    -- Validate token format (12 character alphanumeric)
    IF p_token_code !~ '^[A-Z0-9]{12}$' THEN
        RETURN FALSE;
    END IF;

    -- Check if token exists and is not expired
    RETURN EXISTS (
        SELECT 1 FROM token
        WHERE code = p_token_code
            AND status = 'pending'
            AND expires_at > NOW()
    );
END;
$$ LANGUAGE plpgsql;

-- Function to safely delete expired tokens and related data
CREATE OR REPLACE FUNCTION cleanup_expired_tokens()
RETURNS INTEGER AS $$
DECLARE
    v_deleted_count INTEGER := 0;
BEGIN
    -- Update expired tokens status
    UPDATE token
    SET status = 'expired'
    WHERE expires_at <= NOW()
        AND status = 'pending';

    GET DIAGNOSTICS v_deleted_count = ROW_COUNT;

    RETURN v_deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Function to validate polygon coordinates and prevent malicious geometries
CREATE OR REPLACE FUNCTION validate_polygon_geometry(
    p_geometry GEOMETRY
)
RETURNS BOOLEAN AS $$
DECLARE
    v_area DECIMAL(12,2);
    v_vertex_count INTEGER;
BEGIN
    -- Check if geometry is valid
    IF NOT ST_IsValid(p_geometry) THEN
        RAISE EXCEPTION 'Invalid polygon geometry';
    END IF;

    -- Check if it's actually a polygon
    IF ST_GeometryType(p_geometry) != 'ST_Polygon' THEN
        RAISE EXCEPTION 'Geometry must be a polygon';
    END IF;

    -- Check SRID is correct
    IF ST_SRID(p_geometry) != 4326 THEN
        RAISE EXCEPTION 'Polygon must use SRID 4326 (WGS84)';
    END IF;

    -- Calculate area
    v_area := ST_Area(p_geometry::geography);

    -- Enforce maximum area (100,000 sq meters = 10 hectares)
    IF v_area > 100000 THEN
        RAISE EXCEPTION 'Polygon area cannot exceed 100,000 square meters';
    END IF;

    -- Check vertex count (prevent overly complex polygons)
    v_vertex_count := ST_NPoints(p_geometry);
    IF v_vertex_count > 1000 THEN
        RAISE EXCEPTION 'Polygon cannot have more than 1000 vertices';
    END IF;

    RETURN TRUE;
END;
$$ LANGUAGE plpgsql;

-- Trigger to validate polygon geometry on insert/update
CREATE OR REPLACE FUNCTION validate_polygon_on_change()
RETURNS TRIGGER AS $$
BEGIN
    -- Validate geometry
    PERFORM validate_polygon_geometry(NEW.geometry);

    -- Ensure business exists and is active
    IF NOT EXISTS (
        SELECT 1 FROM business
        WHERE id = NEW.business_id AND status = 'active'
    ) THEN
        RAISE EXCEPTION 'Business must exist and be active';
    END IF;

    -- Prevent duplicate polygon names for same business
    IF EXISTS (
        SELECT 1 FROM polygon
        WHERE business_id = NEW.business_id
            AND name = NEW.name
            AND id != NEW.id
            AND is_active = TRUE
    ) THEN
        RAISE EXCEPTION 'Polygon name must be unique per business';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_polygon_validate_on_change
    BEFORE INSERT OR UPDATE ON polygon
    FOR EACH ROW
    EXECUTE FUNCTION validate_polygon_on_change();

-- Function to validate business subscription requirements
CREATE OR REPLACE FUNCTION validate_business_subscription()
RETURNS TRIGGER AS $$
BEGIN
    -- Ensure business exists
    IF NOT EXISTS (
        SELECT 1 FROM business WHERE id = NEW.business_id AND status = 'active'
    ) THEN
        RAISE EXCEPTION 'Business must exist and be active';
    END IF;

    -- Validate polygon exists if polygon_id is provided
    IF NEW.polygon_id IS NOT NULL THEN
        IF NOT EXISTS (
            SELECT 1 FROM polygon
            WHERE id = NEW.polygon_id
                AND business_id = NEW.business_id
                AND is_active = TRUE
        ) THEN
            RAISE EXCEPTION 'Polygon must exist and belong to the business';
        END IF;
    END IF;

    -- Ensure pricing tier exists if provided
    IF NEW.pricing_tier_id IS NOT NULL THEN
        IF NOT EXISTS (
            SELECT 1 FROM polygon_pricing_config
            WHERE id = NEW.pricing_tier_id AND is_active = TRUE
        ) THEN
            RAISE EXCEPTION 'Pricing tier must exist and be active';
        END IF;
    END IF;

    -- Validate monetary values and limits
    IF NEW.base_monthly_fee < 0 THEN
        RAISE EXCEPTION 'Subscription base monthly fee must be positive';
    END IF;

    IF NEW.points_balance < 0 THEN
        RAISE EXCEPTION 'Points balance cannot be negative';
    END IF;

    IF NEW.next_billing_date <= NEW.billing_cycle_start THEN
        RAISE EXCEPTION 'Next billing date must be after billing cycle start';
    END IF;

    IF NEW.expires_at <= NEW.billing_cycle_start THEN
        RAISE EXCEPTION 'Billing cycle end must be after start';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_subscription_validate
    BEFORE INSERT OR UPDATE ON subscription
    FOR EACH ROW
    EXECUTE FUNCTION validate_business_subscription();

-- Function to rate limit operations by user
CREATE OR REPLACE FUNCTION check_rate_limit(
    p_user_id VARCHAR(255),
    p_operation VARCHAR(50),
    p_limit INTEGER,
    p_window_minutes INTEGER DEFAULT 60
)
RETURNS BOOLEAN AS $$
DECLARE
    v_count INTEGER;
BEGIN
    -- Count operations in the time window
    SELECT COUNT(*) INTO v_count
    FROM system_log
    WHERE user_id = p_user_id
        AND type = p_operation
        AND started_at >= NOW() - (p_window_minutes || ' minutes')::INTERVAL;

    RETURN v_count < p_limit;
END;
$$ LANGUAGE plpgsql;

-- Function to log security events
CREATE OR REPLACE FUNCTION log_security_event(
    p_user_id VARCHAR(255),
    p_event_type VARCHAR(50),
    p_message TEXT,
    p_country VARCHAR(100),
    p_metadata JSONB DEFAULT NULL,
    p_ip_address INET DEFAULT NULL
)
RETURNS VOID AS $$
BEGIN
    INSERT INTO system_log (
        id,
        title,
        description,
        type,
        severity,
        country,
        metadata,
        user_id,
        ip_address,
        started_at
    )
    VALUES (
        generate_ulid(),
        p_event_type,
        p_message,
        p_event_type,
        'warning',
        p_country,
        p_metadata,
        p_user_id,
        p_ip_address::TEXT,
        NOW()
    );
END;
$$ LANGUAGE plpgsql;

-- Data anonymization function for GDPR compliance
CREATE OR REPLACE FUNCTION anonymize_customer_data(
    p_customer_id VARCHAR(255)
)
RETURNS VOID AS $$
DECLARE
    v_country VARCHAR(100);
BEGIN
    -- Get customer country before anonymization
    SELECT country INTO v_country
    FROM customer
    WHERE id = p_customer_id;

    -- Anonymize customer data
    UPDATE customer
    SET
        email = 'anonymized_' || p_customer_id || '@deleted.local',
        first_name = 'deleted',
        last_name = 'user',
        phone_number = 'deleted_' || p_customer_id,
        status = 'deleted'
    WHERE id = p_customer_id;

    -- Remove sensitive notification data
    DELETE FROM notification
    WHERE recipient_id = p_customer_id AND recipient_type = 'customer';

    -- Log the anonymization
    PERFORM log_security_event(
        p_customer_id,
        'data_anonymization',
        'Customer data anonymized for GDPR compliance',
        COALESCE(v_country, 'UNKNOWN'),
        jsonb_build_object('customer_id', p_customer_id)
    );
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON FUNCTION validate_token_security IS 'Validates token format and security requirements';
COMMENT ON FUNCTION cleanup_expired_tokens IS 'Safely removes expired tokens and related data';
COMMENT ON FUNCTION validate_polygon_geometry IS 'Validates polygon geometry constraints and prevents malicious input';
COMMENT ON FUNCTION check_rate_limit IS 'Implements rate limiting for user operations';
COMMENT ON FUNCTION log_security_event IS 'Logs security-related events for monitoring';
COMMENT ON FUNCTION anonymize_customer_data IS 'Anonymizes customer data for GDPR compliance';

COMMENT ON TABLE polygon IS 'Geo Pay business polygons for location-based payments';
COMMENT ON TABLE polygon_pricing_config IS 'Dynamic area-based pricing configuration';
COMMENT ON TABLE polygon_verification IS 'Physical verification records for polygons';
COMMENT ON TABLE polygon_verification_request IS 'Business requests for physical verification';

-- =====================================================
-- 8. PERMISSION AND ROLE TABLES
-- =====================================================

CREATE TABLE permission (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    resource VARCHAR(255) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE role (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE role_permission (
    role_id VARCHAR(255) NOT NULL,
    permission_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    PRIMARY KEY (role_id, permission_id),
    CONSTRAINT fk_role_permission_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permission_permission FOREIGN KEY (permission_id) REFERENCES permission(id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_permission_name ON permission(name);
CREATE INDEX idx_permission_resource ON permission(resource);
CREATE INDEX idx_permission_action ON permission(action);

CREATE INDEX idx_role_name ON role(name);

CREATE INDEX idx_role_permission_role ON role_permission(role_id);
CREATE INDEX idx_role_permission_permission ON role_permission(permission_id);

-- Triggers
CREATE TRIGGER trg_permission_updated_at
    BEFORE UPDATE ON permission
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_role_updated_at
    BEFORE UPDATE ON role
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Function to automatically set permission name before insert/update
CREATE OR REPLACE FUNCTION set_permission_name()
RETURNS TRIGGER AS $$
BEGIN
    NEW.name := NEW.resource || ':' || NEW.action;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_permission_set_name
    BEFORE INSERT OR UPDATE ON permission
    FOR EACH ROW
    EXECUTE FUNCTION set_permission_name();

-- Comments
COMMENT ON TABLE permission IS 'System permissions for role-based access control';
COMMENT ON TABLE role IS 'User roles containing collections of permissions';
COMMENT ON TABLE role_permission IS 'Junction table linking roles to permissions';

-- =====================================================
-- 8.1. ADMIN ROLE JUNCTION TABLE
-- =====================================================

CREATE TABLE admin_role (
    admin_id VARCHAR(255) NOT NULL,
    role_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    PRIMARY KEY (admin_id, role_id),
    CONSTRAINT fk_admin_role_admin FOREIGN KEY (admin_id) REFERENCES admin(id) ON DELETE CASCADE,
    CONSTRAINT fk_admin_role_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_admin_role_admin ON admin_role(admin_id);
CREATE INDEX idx_admin_role_role ON admin_role(role_id);

-- Triggers
CREATE TRIGGER trg_admin_role_updated_at
    BEFORE UPDATE ON admin_role
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE admin_role IS 'Junction table linking admin users to roles';

-- =====================================================
-- 9. SYSTEM LOG TABLES
-- =====================================================

CREATE TABLE system_log (
    id VARCHAR(255) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    level INTEGER DEFAULT 1,
    severity VARCHAR(20) DEFAULT 'info',
    country VARCHAR(100),
    user_id VARCHAR(255),
    business_id VARCHAR(255),
    status VARCHAR(20),
    message TEXT,
    ip_address VARCHAR(255),
    resource_type VARCHAR(50),
    resource_id VARCHAR(255),
    metadata JSONB,
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at TIMESTAMP WITH TIME ZONE
);

-- Indexes
CREATE INDEX idx_system_log_level ON system_log(level);
CREATE INDEX idx_system_log_type ON system_log(type);
CREATE INDEX idx_system_log_severity ON system_log(severity);
CREATE INDEX idx_system_log_country ON system_log(country);
CREATE INDEX idx_system_log_user ON system_log(user_id);
CREATE INDEX idx_system_log_started ON system_log(started_at DESC);

-- Comments
COMMENT ON TABLE system_log IS 'System logs for monitoring and debugging';

-- =====================================================
-- 10. SERVICE BUS TABLES (Outbox/Inbox Pattern)
-- =====================================================

CREATE TABLE service_outbox (
    id VARCHAR(255) PRIMARY KEY,
    topic VARCHAR(255) NOT NULL,
    entity VARCHAR(255) DEFAULT '',
    entity_id VARCHAR(255) DEFAULT '',
    payload JSONB NOT NULL,
    headers JSONB DEFAULT '{}',
    available_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'pending',
    attempts INTEGER DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE TABLE service_inbox (
    id VARCHAR(255) PRIMARY KEY,
    topic VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) DEFAULT 'received',
    attempts INTEGER DEFAULT 0,
    last_error TEXT,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

-- Indexes
CREATE INDEX idx_outbox_topic ON service_outbox(topic);
CREATE INDEX idx_outbox_status_available ON service_outbox(status, available_at, created_at);
CREATE INDEX idx_inbox_topic ON service_inbox(topic);
CREATE INDEX idx_inbox_idempotency ON service_inbox(idempotency_key);

-- Triggers
CREATE TRIGGER trg_outbox_updated_at
    BEFORE UPDATE ON service_outbox
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_inbox_updated_at
    BEFORE UPDATE ON service_inbox
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE service_outbox IS 'Outbox pattern for reliable message publishing';
COMMENT ON TABLE service_inbox IS 'Inbox pattern for idempotent message consumption';

-- =====================================================
-- 11. NOTIFICATION SERVICE TABLES
-- =====================================================

CREATE TABLE notification_template (
    id VARCHAR(255) PRIMARY KEY,
    template_name VARCHAR(100) NOT NULL,
    template_type VARCHAR(50) NOT NULL CHECK (template_type IN ('email', 'sms', 'push', 'in_app', 'document')),
    country VARCHAR(100) NOT NULL,
    subject VARCHAR(200),
    body_template TEXT NOT NULL,
    variables JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_by VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uq_notification_template_name_type_country UNIQUE (template_name, template_type, country)
);



CREATE TABLE notification (
    id VARCHAR(255) PRIMARY KEY,
    template_id VARCHAR(255),
    recipient_id VARCHAR(255),
    recipient_type VARCHAR(20) CHECK (recipient_type IN ('customer', 'business', 'admin', 'external')),
    recipient_email VARCHAR(255),
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('email', 'sms', 'push', 'in_app')),
    priority VARCHAR(10) DEFAULT 'normal' CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    country VARCHAR(100) NOT NULL,
    subject VARCHAR(200),
    content TEXT NOT NULL,
    content_type VARCHAR(20) DEFAULT 'text/plain' NOT NULL CHECK (content_type IN ('text/plain', 'text/html')),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'delivered', 'failed', 'cancelled', 'fulfilled')),
    scheduled_at TIMESTAMPTZ,
    sent_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    failed_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_notification_template FOREIGN KEY (template_id) REFERENCES notification_template(id)
);

-- Indexes
CREATE INDEX idx_notification_template_type ON notification_template(template_type);
CREATE INDEX idx_notification_template_country ON notification_template(country);
CREATE INDEX idx_notification_template_active ON notification_template(is_active) WHERE is_active = TRUE;

CREATE INDEX idx_notification_recipient ON notification(recipient_id, recipient_type, recipient_email);
CREATE INDEX idx_notification_status ON notification(status);
CREATE INDEX idx_notification_channel ON notification(channel);
CREATE INDEX idx_notification_priority ON notification(priority);
CREATE INDEX idx_notification_country ON notification(country);
CREATE INDEX idx_notification_scheduled ON notification(scheduled_at);
CREATE INDEX idx_notification_created_at ON notification(created_at);
CREATE INDEX idx_notification_content_type ON notification(content_type);
CREATE INDEX idx_notification_expires_at ON notification(expires_at) WHERE expires_at IS NOT NULL;

-- =====================================================
-- 11.1 PUSH TOKEN REGISTRY (Backend-owned for Expo/FCM)
-- =====================================================

CREATE TABLE push_token (
    id VARCHAR(255) PRIMARY KEY,
    recipient_id VARCHAR(255) NOT NULL,
    recipient_type VARCHAR(20) NOT NULL CHECK (recipient_type IN ('customer', 'business', 'admin')),

    -- Device/app identity
    device_id VARCHAR(255) NOT NULL,
    platform VARCHAR(20) NOT NULL CHECK (platform IN ('ios', 'android', 'web')),
    provider VARCHAR(20) NOT NULL CHECK (provider IN ('expo', 'fcm')),

    -- Raw provider token
    token TEXT NOT NULL,

    app_version VARCHAR(50),
    device_model VARCHAR(100),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- One active token per (recipient, device, provider)
    CONSTRAINT uq_push_token_owner_device_provider
        UNIQUE (recipient_id, recipient_type, device_id, provider)
);

CREATE INDEX idx_push_token_recipient
    ON push_token(recipient_id, recipient_type)
    WHERE is_active = TRUE;

CREATE INDEX idx_push_token_provider_platform
    ON push_token(provider, platform)
    WHERE is_active = TRUE;

CREATE TRIGGER trg_push_token_updated_at
    BEFORE UPDATE ON push_token
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE push_token IS 'Backend-owned push token registry for Expo/FCM portability';

-- Triggers
CREATE TRIGGER trg_notification_template_updated_at
    BEFORE UPDATE ON notification_template
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_notification_updated_at
    BEFORE UPDATE ON notification
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE notification_template IS 'Reusable notification templates';
COMMENT ON TABLE notification IS 'Individual notification records';

-- =====================================================
-- 4.5. TOKEN HISTORY TABLE
-- =====================================================

CREATE TABLE token_history (
    id VARCHAR(255) PRIMARY KEY,
    token_id VARCHAR(255) NOT NULL,
    from_status VARCHAR(20) NOT NULL,
    to_status VARCHAR(20) NOT NULL,
    country VARCHAR(100) NOT NULL,
    actor_id VARCHAR(255),
    actor_type VARCHAR(20) CHECK (actor_type IN ('sender', 'recipient', 'system')),
    method VARCHAR(50) CHECK (method IN ('scan', 'ussd', 'code')),
    reason TEXT,
    ip_address INET,
    device_info JSONB,
    metadata JSONB,
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_th_token FOREIGN KEY (token_id) REFERENCES token(id)
);

-- Indexes for token history
CREATE INDEX idx_th_token_id ON token_history(token_id);
CREATE INDEX idx_th_from_status ON token_history(from_status);
CREATE INDEX idx_th_to_status ON token_history(to_status);
CREATE INDEX idx_th_country ON token_history(country);
CREATE INDEX idx_th_actor_id ON token_history(actor_id);
CREATE INDEX idx_th_changed_at ON token_history(changed_at DESC);

-- Trigger for token history
CREATE TRIGGER trg_th_updated_at
    BEFORE UPDATE ON token_history
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add trigger for token table
CREATE TRIGGER trg_token_updated_at
    BEFORE UPDATE ON token
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE token_history IS 'Tracks all token status changes with audit trail';

-- =====================================================
-- 4.6. TOKEN REQUEST TABLE
-- =====================================================

CREATE TABLE token_request (
    id VARCHAR(255) PRIMARY KEY,
    token_id VARCHAR(255) NOT NULL,
    recipient_id VARCHAR(255) NOT NULL,
    sender_id VARCHAR(255) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'expired', 'cancelled')),
    requested_at TIMESTAMPTZ NOT NULL,
    approved_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    rejection_reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_token_request_token FOREIGN KEY (token_id) REFERENCES token(id) ON DELETE CASCADE,
    CONSTRAINT fk_token_request_sender FOREIGN KEY (sender_id) REFERENCES customer(id) ON DELETE CASCADE
);

-- Indexes for token_request
CREATE INDEX idx_token_request_token_id ON token_request(token_id);
CREATE INDEX idx_token_request_recipient_id ON token_request(recipient_id);
CREATE INDEX idx_token_request_sender_id ON token_request(sender_id);
CREATE INDEX idx_token_request_status ON token_request(status);
CREATE INDEX idx_token_request_token_recipient ON token_request(token_id, recipient_id);
CREATE INDEX idx_token_request_sender_recipient ON token_request(sender_id, recipient_id);
CREATE INDEX idx_token_request_requested_at ON token_request(requested_at DESC);

-- Trigger for token_request
CREATE TRIGGER trg_token_request_updated_at
    BEFORE UPDATE ON token_request
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE token_request IS 'Tracks redemption requests for conditional tokens with requester details and rejection tracking';
COMMENT ON COLUMN token_request.requested_at IS 'When the redemption request was made';

-- =====================================================
-- 13. ANALYTICS SERVICE TABLES
-- =====================================================

CREATE TABLE analytics_event (
    id VARCHAR(255) PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    event_category VARCHAR(50) NOT NULL,
    user_id VARCHAR(255),
    session_id VARCHAR(255),
    country VARCHAR(100) NOT NULL,
    properties JSONB,
    device_info JSONB,
    location GEOMETRY(POINT, 4326),
    ip_address INET,
    user_agent TEXT,
    referrer TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE analytics_metric (
    id VARCHAR(255) PRIMARY KEY,
    metric_name VARCHAR(100) NOT NULL,
    metric_type VARCHAR(50) NOT NULL CHECK (metric_type IN ('counter', 'gauge', 'histogram')),
    country VARCHAR(100) NOT NULL,
    value DECIMAL(20,4) NOT NULL,
    tags JSONB,
    timestamp TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes for analytics (time-series optimized)
CREATE INDEX idx_analytics_event_type_time ON analytics_event(event_type, created_at DESC);
CREATE INDEX idx_analytics_event_user_time ON analytics_event(user_id, created_at DESC);
CREATE INDEX idx_analytics_event_country ON analytics_event(country);
CREATE INDEX idx_analytics_event_session ON analytics_event(session_id);
CREATE INDEX idx_analytics_event_location ON analytics_event USING GIST(location);
CREATE INDEX idx_analytics_event_properties ON analytics_event USING GIN(properties);

CREATE INDEX idx_analytics_metric_name_time ON analytics_metric(metric_name, timestamp DESC);
CREATE INDEX idx_analytics_metric_type_time ON analytics_metric(metric_type, timestamp DESC);
CREATE INDEX idx_analytics_metric_country ON analytics_metric(country);
CREATE INDEX idx_analytics_metric_tags ON analytics_metric USING GIN(tags);

-- Comments
COMMENT ON TABLE analytics_event IS 'User behavior and system events';
COMMENT ON TABLE analytics_metric IS 'System metrics and KPIs';

-- =====================================================
-- 14. MIGRATION VERIFICATION
-- =====================================================

CREATE OR REPLACE FUNCTION verify_operations_migration()
RETURNS JSONB AS $$
DECLARE
    v_table_count INT;
    v_index_count INT;
    v_result JSONB;
BEGIN
    -- Count created tables
    SELECT COUNT(*) INTO v_table_count
    FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name IN (
        'admin', 'customer', 'business',
        'mandate', 'token',
        'polygon', 'polygon_history', 'polygon_pricing_config', 'polygon_approval', 'joint',
        'polygon_verification', 'polygon_verification_request',
        'subscription', 'permission', 'system_log',
        'service_outbox', 'service_inbox',
        'notification_template', 'notification',
        'analytics_event', 'analytics_metric'
    );

    -- Count indexes
    SELECT COUNT(*) INTO v_index_count
    FROM pg_indexes
    WHERE schemaname = 'public' AND tablename IN (
        'admin', 'customer', 'business',
        'mandate', 'token',
        'polygon', 'polygon_history', 'polygon_pricing_config', 'polygon_approval', 'joint',
        'polygon_verification', 'polygon_verification_request',
        'subscription', 'permission', 'system_log',
        'service_outbox', 'service_inbox',
        'notification_template', 'notification',
        'analytics_event', 'analytics_metric'
    );

    v_result := jsonb_build_object(
        'migration_status', 'completed',
        'tables_created', v_table_count,
        'expected_tables', 20,
        'indexes_created', v_index_count,
        'services', jsonb_build_array(
            'User Management',
            'Wallet Management',
            'Token and Transaction Service',
            'Withdrawal Service',
            'Geo Pay Service',
            'Subscription Service',
            'Permission Service',
            'System Logging',
            'Service Bus',
            'QR Code Service',
            'Notification Service',
            'Analytics Service'
        )
    );

    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Run verification
SELECT verify_operations_migration();

-- =====================================================
-- ENHANCED PERFORMANCE INDEXES
-- =====================================================

CREATE OR REPLACE FUNCTION create_index_if_table_exists(
    p_table_name TEXT,
    p_index_name TEXT,
    p_index_sql TEXT
) RETURNS VOID AS $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.tables
        WHERE table_schema = 'public'
          AND table_name = p_table_name
    ) THEN
        EXECUTE p_index_sql;
    ELSE
        RAISE NOTICE 'Skipping index % because table % does not exist', p_index_name, p_table_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION comment_on_index_if_exists(
    p_index_name TEXT,
    p_comment TEXT
) RETURNS VOID AS $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_class
        WHERE relname = p_index_name
          AND relkind = 'i'
    ) THEN
        EXECUTE format('COMMENT ON INDEX %I IS %L', p_index_name, p_comment);
    ELSE
        RAISE NOTICE 'Skipping comment for index % because it does not exist', p_index_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Compound indexes for common query patterns
SELECT create_index_if_table_exists(
    'token',
    'idx_token_status_expires',
    'CREATE INDEX IF NOT EXISTS idx_token_status_expires ON token(status, expires_at, country)'
);
SELECT create_index_if_table_exists(
    'token',
    'idx_token_sender_status',
    'CREATE INDEX IF NOT EXISTS idx_token_sender_status ON token(sender_id, status, country)'
);
SELECT create_index_if_table_exists(
    'token',
    'idx_token_code_status',
    'CREATE INDEX IF NOT EXISTS idx_token_code_status ON token(code, status, country) WHERE status != ''expired'''
);

-- NOTE: Transaction indexes are in CBS (transaction table)

SELECT create_index_if_table_exists(
    'mandate',
    'idx_mandate_status_expires',
    'CREATE INDEX IF NOT EXISTS idx_mandate_status_expires ON mandate(status, expires_at, country)'
);
SELECT create_index_if_table_exists(
    'mandate',
    'idx_mandate_customer_status',
    'CREATE INDEX IF NOT EXISTS idx_mandate_customer_status ON mandate(customer_id, status) WHERE customer_id IS NOT NULL'
);
SELECT create_index_if_table_exists(
    'mandate',
    'idx_mandate_business_status',
    'CREATE INDEX IF NOT EXISTS idx_mandate_business_status ON mandate(business_id, status) WHERE business_id IS NOT NULL'
);

-- Polygon-specific performance indexes
SELECT create_index_if_table_exists(
    'polygon',
    'idx_polygon_business_active',
    'CREATE INDEX IF NOT EXISTS idx_polygon_business_active ON polygon(business_id, is_active) WHERE is_active = TRUE'
);
SELECT create_index_if_table_exists(
    'polygon',
    'idx_polygon_overlaps_verified',
    'CREATE INDEX IF NOT EXISTS idx_polygon_overlaps_verified ON polygon(allow_overlaps, physically_verified, is_active)'
);
SELECT create_index_if_table_exists(
    'polygon',
    'idx_polygon_area_active',
    'CREATE INDEX IF NOT EXISTS idx_polygon_area_active ON polygon(area_square_meters, is_active) WHERE is_active = TRUE'
);
SELECT create_index_if_table_exists(
    'polygon',
    'idx_polygon_geometry_overlaps',
    'CREATE INDEX IF NOT EXISTS idx_polygon_geometry_overlaps ON polygon USING GIST(geometry) WHERE is_active = TRUE AND allow_overlaps = TRUE'
);

-- Polygon overlap history indexes removed - table no longer exists

-- Pricing configuration indexes
SELECT create_index_if_table_exists(
    'polygon_pricing_config',
    'idx_polygon_pricing_active_area',
    'CREATE INDEX IF NOT EXISTS idx_polygon_pricing_active_area ON polygon_pricing_config(is_active, country, minimum_area_square_meters, maximum_area_square_meters) WHERE is_active = TRUE'
);
SELECT create_index_if_table_exists(
    'polygon_pricing_config',
    'idx_polygon_pricing_effective_dates',
    'CREATE INDEX IF NOT EXISTS idx_polygon_pricing_effective_dates ON polygon_pricing_config(country, effective_from, effective_to, is_active)'
);

-- Subscription performance indexes
SELECT create_index_if_table_exists(
    'subscription',
    'idx_subscription_active',
    'CREATE INDEX IF NOT EXISTS idx_subscription_active ON subscription(business_id, status, expires_at) WHERE status = ''active'''
);
SELECT create_index_if_table_exists(
    'subscription',
    'idx_subscription_polygon_active',
    'CREATE INDEX IF NOT EXISTS idx_subscription_polygon_active ON subscription(polygon_id, status) WHERE polygon_id IS NOT NULL AND status = ''active'''
);
-- NOTE: Withdrawal indexes are in CBS (sponsor_instruction table)

-- Service bus performance indexes
SELECT create_index_if_table_exists(
    'service_outbox',
    'idx_service_outbox_processing',
    'CREATE INDEX IF NOT EXISTS idx_service_outbox_processing ON service_outbox(status, available_at, created_at) WHERE status IN (''pending'', ''processing'')'
);
SELECT create_index_if_table_exists(
    'service_inbox',
    'idx_service_inbox_processing',
    'CREATE INDEX IF NOT EXISTS idx_service_inbox_processing ON service_inbox(status, created_at DESC) WHERE status IN (''received'', ''failed'')'
);
SELECT create_index_if_table_exists(
    'service_inbox',
    'idx_service_inbox_topic_status',
    'CREATE INDEX IF NOT EXISTS idx_service_inbox_topic_status ON service_inbox(topic, status, created_at DESC)'
);

-- QR code performance indexes
-- Notification system indexes
SELECT create_index_if_table_exists(
    'notification',
    'idx_notification_recipient_status',
    'CREATE INDEX IF NOT EXISTS idx_notification_recipient_status ON notification(recipient_id, recipient_type, status, country, created_at DESC)'
);
SELECT create_index_if_table_exists(
    'notification',
    'idx_notification_channel_priority',
    'CREATE INDEX IF NOT EXISTS idx_notification_channel_priority ON notification(channel, priority, status, country, scheduled_at)'
);
SELECT create_index_if_table_exists(
    'notification',
    'idx_notification_scheduled_pending',
    'CREATE INDEX IF NOT EXISTS idx_notification_scheduled_pending ON notification(scheduled_at, status, country) WHERE status = ''pending'' AND scheduled_at IS NOT NULL'
);
SELECT create_index_if_table_exists(
    'notification_template',
    'idx_notification_template_active',
    'CREATE INDEX IF NOT EXISTS idx_notification_template_active ON notification_template(is_active) WHERE is_active = TRUE'
);

-- Analytics performance indexes
SELECT create_index_if_table_exists(
    'analytics_event',
    'idx_analytics_event_type_user_time',
    'CREATE INDEX IF NOT EXISTS idx_analytics_event_type_user_time ON analytics_event(event_type, user_id, country, created_at DESC)'
);
SELECT create_index_if_table_exists(
    'analytics_event',
    'idx_analytics_event_category_time',
    'CREATE INDEX IF NOT EXISTS idx_analytics_event_category_time ON analytics_event(event_category, country, created_at DESC)'
);
SELECT create_index_if_table_exists(
    'analytics_event',
    'idx_analytics_event_session_time',
    'CREATE INDEX IF NOT EXISTS idx_analytics_event_session_time ON analytics_event(session_id, country, created_at DESC) WHERE session_id IS NOT NULL'
);
SELECT create_index_if_table_exists(
    'analytics_event',
    'idx_analytics_event_location_time',
    'CREATE INDEX IF NOT EXISTS idx_analytics_event_location_time ON analytics_event USING GIST(location, created_at) WHERE location IS NOT NULL'
);

SELECT create_index_if_table_exists(
    'analytics_metric',
    'idx_analytics_metric_name_timestamp',
    'CREATE INDEX IF NOT EXISTS idx_analytics_metric_name_timestamp ON analytics_metric(metric_name, country, timestamp DESC)'
);
SELECT create_index_if_table_exists(
    'analytics_metric',
    'idx_analytics_metric_type_timestamp',
    'CREATE INDEX IF NOT EXISTS idx_analytics_metric_type_timestamp ON analytics_metric(metric_type, country, timestamp DESC)'
);

-- System log performance indexes
SELECT create_index_if_table_exists(
    'system_log',
    'idx_system_log_level_time',
    'CREATE INDEX IF NOT EXISTS idx_system_log_level_time ON system_log(level, country, started_at DESC)'
);
SELECT create_index_if_table_exists(
    'system_log',
    'idx_system_log_type_level_time',
    'CREATE INDEX IF NOT EXISTS idx_system_log_type_level_time ON system_log(type, level, country, started_at DESC)'
);
SELECT create_index_if_table_exists(
    'system_log',
    'idx_system_log_user_time',
    'CREATE INDEX IF NOT EXISTS idx_system_log_user_time ON system_log(user_id, country, started_at DESC) WHERE user_id IS NOT NULL'
);
SELECT create_index_if_table_exists(
    'system_log',
    'idx_system_log_resource_time',
    'CREATE INDEX IF NOT EXISTS idx_system_log_resource_time ON system_log(resource_type, resource_id, country, started_at DESC) WHERE resource_id IS NOT NULL'
);

-- Product performance indexes
SELECT create_index_if_table_exists(
  'product',
  'idx_product_name_trgm',
  'CREATE INDEX IF NOT EXISTS idx_product_name_trgm ON product USING GIN (LOWER(name) gin_trgm_ops)'
);
SELECT create_index_if_table_exists(
  'product',
  'idx_product_sku_trgm',
  'CREATE INDEX IF NOT EXISTS idx_product_sku_trgm ON product USING GIN (LOWER(COALESCE(sku, '''')) gin_trgm_ops)'
);
SELECT create_index_if_table_exists(
  'product',
  'idx_product_description_trgm',
  'CREATE INDEX IF NOT EXISTS idx_product_description_trgm ON product USING GIN (LOWER(COALESCE(description, '''')) gin_trgm_ops)'
);
SELECT create_index_if_table_exists(
  'product',
  'idx_product_category_trgm',
  'CREATE INDEX IF NOT EXISTS idx_product_category_trgm ON product USING GIN (LOWER(COALESCE(category, '''')) gin_trgm_ops)'
);

-- Polygon verification indexes for performance
SELECT create_index_if_table_exists(
    'polygon_verification',
    'idx_polygon_verification_polygon_status',
    'CREATE INDEX IF NOT EXISTS idx_polygon_verification_polygon_status ON polygon_verification(polygon_id, verification_status)'
);
SELECT create_index_if_table_exists(
    'polygon_verification',
    'idx_polygon_verification_verifier_time',
    'CREATE INDEX IF NOT EXISTS idx_polygon_verification_verifier_time ON polygon_verification(verified_by, created_at DESC)'
);

SELECT create_index_if_table_exists(
    'polygon_verification_request',
    'idx_polygon_verification_request_business_status',
    'CREATE INDEX IF NOT EXISTS idx_polygon_verification_request_business_status ON polygon_verification_request(business_id, status, created_at DESC)'
);
SELECT create_index_if_table_exists(
    'polygon_verification_request',
    'idx_polygon_verification_request_agent_scheduled',
    'CREATE INDEX IF NOT EXISTS idx_polygon_verification_request_agent_scheduled ON polygon_verification_request(assigned_agent_id, scheduled_at) WHERE assigned_agent_id IS NOT NULL'
);

-- Comments
SELECT comment_on_index_if_exists(
    'idx_token_status_expires',
    'Optimizes token cleanup and expiry queries'
);
-- NOTE: Transaction indexes and comments are in CBS
SELECT comment_on_index_if_exists(
    'idx_polygon_geometry_overlaps',
    'Spatial index for efficient overlap detection'
);
SELECT comment_on_index_if_exists(
    'idx_service_outbox_processing',
    'Optimizes outbox pattern message processing'
);
SELECT comment_on_index_if_exists(
    'idx_notification_scheduled_pending',
    'Optimizes scheduled notification processing'
);

-- =====================================================
-- FINAL VALIDATION
-- =====================================================

-- Validate that all required operations tables are created
DO $$
BEGIN
    -- Check if all critical operations tables exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'polygon') THEN
        RAISE EXCEPTION 'Critical table polygon not found';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'token') THEN
        RAISE EXCEPTION 'Critical table token not found';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'role') THEN
        RAISE EXCEPTION 'Critical table role not found';
    END IF;

    -- Validate PostGIS extension is loaded
    IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'postgis') THEN
        RAISE EXCEPTION 'PostGIS extension not loaded';
    END IF;

    -- Validate at least one pricing tier exists for polygon calculations
    INSERT INTO polygon_pricing_config (
        id, tier_name, country, price_per_square_meter,
        minimum_area_square_meters, maximum_area_square_meters,
        effective_from, is_active
    ) VALUES (
        generate_ulid(), 'small', 'NG', 10.00, 0, 500,
        CURRENT_TIMESTAMP, TRUE
    ),
    (
        generate_ulid(), 'medium', 'NG', 8.00, 501, 2000,
        CURRENT_TIMESTAMP, TRUE
    ),
    (
        generate_ulid(), 'large', 'NG', 6.00, 2001, NULL,
        CURRENT_TIMESTAMP, TRUE
    )
    ON CONFLICT DO NOTHING;

    RAISE NOTICE 'Operations system migration validation passed!';
END
$$;

-- =====================================================
-- SEED NOTIFICATION TEMPLATES
-- =====================================================
-- In-app seeds (template_type = in_app): only token_redemption_approval_request and system_plain.
-- Other flows use push templates below (or email/sms/document where seeded).

-- Seed initial notification templates
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
-- Token Redemption Approval Request (Nigeria)
(
    generate_ulid(),
    'token_redemption_approval_request',
    'in_app',
    'NG',
    'Token Redemption Approval Request',
    '<div style="background: #FFFFFF; border-radius: 8px; padding: 16px; border: 1px solid #E5E7EB;">
        <div style="margin-bottom: 16px;">
            <h3 style="margin: 0 0 4px 0; font-size: 16px; font-weight: 600; color: #111827;">Approval Required</h3>
            <p style="margin: 0; font-size: 14px; color: #6B7280;">Action needed within 5 minutes</p>
        </div>
        <div style="margin-bottom: 12px;">
            <p style="margin: 0; font-size: 14px; color: #374151;">
            <strong>{{recipient_name}}</strong>{{#recipient_phone}} <span style="color: #9CA3AF;">({{recipient_phone}})</span>{{/recipient_phone}} wants to redeem token
            </p>
        </div>
        <div style="margin-bottom: 8px; padding-top: 12px; border-top: 1px solid #E5E7EB;">
            <div style="display: flex; justify-content: space-between; align-items: center;">
            <span style="font-size: 12px; color: #6B7280; text-transform: uppercase; letter-spacing: 0.5px;">Token Code</span>
            <span style="font-family: monospace; font-size: 14px; font-weight: 600; color: #111827;">{{token_code}}</span>
            </div>
        </div>
        <div style="padding-top: 8px; border-top: 1px solid #E5E7EB;">
            <div style="display: flex; justify-content: space-between; align-items: center;">
            <span style="font-size: 12px; color: #6B7280; text-transform: uppercase; letter-spacing: 0.5px;">Amount</span>
            <span style="font-size: 16px; font-weight: 600; color: #111827;">{{amount_formatted}}</span>
            </div>
        </div>
    </div>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Generic cron/system message (Nigeria): subject and body come from metadata (Mustache).
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'system_plain',
    'in_app',
    'NG',
    '{{subject}}',
    '<div style="background: #FFFFFF; border-radius: 8px; padding: 16px; border: 1px solid #E5E7EB; font-size: 14px; color: #374151;">{{body}}</div>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- =====================================================
-- PUSH NOTIFICATION TEMPLATES (Expo/FCM compatible)
-- =====================================================
-- Short plain-text bodies for mobile push. In-app token seeds are only
-- token_redemption_approval_request + system_plain (above); other token flows use push only.

-- Push: Token Redemption Approval Request
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_redemption_approval_request',
    'push',
    'NG',
    '{{recipient_name}} wants your Promeys',
    '{{recipient_name}} is asking to redeem Promeys {{token_code}} for {{amount_formatted}}. You have 5 minutes to approve in the app.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Token Redemption Success
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_redemption_success',
    'push',
    'NG',
    'You received a Promeys',
    'A Promeys from {{sender_name}} (code {{token_code}}) was redeemed. {{amount_formatted}} is now in your wallet.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Token Redemption Rejection
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_redemption_rejection',
    'push',
    'NG',
    'Promeys redemption declined',
    '{{sender_name}} declined the request to redeem Promeys {{token_code}} ({{amount_formatted}}).',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Token Created (Hold Placed)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_created_hold',
    'push',
    'NG',
    'You made a Promeys',
    '{{amount_formatted}} is on hold for Promeys code {{token_code}}. Share it to pay someone, or cancel to release the hold. Unredeemed funds release after {{expires_at}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Token Cancelled
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_cancelled',
    'push',
    'NG',
    'You cancelled a Promeys',
    'Promeys {{token_code}} is cancelled. The {{amount_formatted}} hold is released back to your wallet.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Token Expired
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'token_expired',
    'push',
    'NG',
    'Your Promeys timed out',
    'Promeys {{token_code}} was not redeemed in time. {{amount_formatted}} is back in your wallet.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Transfer Success
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'transfer_success',
    'push',
    'NG',
    'Money Received',
    'You received {{amount_formatted}} from {{sender_name}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Funding Success
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'funding_success',
    'push',
    'NG',
    'Wallet Funded',
    'Your wallet was funded with {{amount_formatted}} via {{display_channel}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Pocket Funding Success
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'pocket_funding_success',
    'push',
    'NG',
    'Pocket Funded',
    '{{amount_formatted}} added to {{pocket_name}}. New balance: {{pocket_balance_after_formatted}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Pocket Withdrawal Success
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'pocket_withdrawal_success',
    'push',
    'NG',
    'Pocket Withdrawal',
    '{{amount_formatted}} withdrawn from {{pocket_name}}. New balance: {{pocket_balance_after_formatted}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Subscription invoice created
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'invoice_created',
    'push',
    'NG',
    'Subscription invoice',
    'New invoice: {{total_due_formatted}} due {{due_at}}. Billing period {{billing_period_start}} to {{billing_period_end}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Subscription payment failed
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'subscription_payment_failed',
    'push',
    'NG',
    'Subscription payment failed',
    'Could not charge subscription. {{total_due_formatted}} due {{due_at}} (attempt {{payment_attempts}}).',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Push: Subscription billing reminder
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'subscription_billing_reminder',
    'push',
    'NG',
    'Upcoming subscription billing',
    'Billing in {{days_until_billing}} day(s). Estimated {{estimated_amount_formatted}} on {{next_billing_date}}.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Statement PDF Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'statement',
    'document',
    'NG',
    'Bank Statement',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <style>
            @page {
                margin: 0;
                size: A4;
            }

            * {
                box-sizing: border-box;
            }

            body {
                font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif;
                margin: 0;
                padding: 0;
                color: #1f2937;
                font-size: 10pt;
                line-height: 1.6;
                background: #ffffff;
            }

            .page-container {
                max-width: 210mm;
                margin: 0 auto;
                padding: 12mm;
                background: #ffffff;
            }

            /* Professional Header */
            .header {
                display: flex;
                justify-content: space-between;
                align-items: flex-start;
                margin-bottom: 20px;
                padding-bottom: 16px;
                border-bottom: 2px solid #0f172a;
            }

            .header-left {
                flex: 1;
            }

            .logo {
                font-size: 26px;
                font-weight: 700;
                color: #0f172a;
                margin: 0 0 4px 0;
                letter-spacing: -0.5px;
            }

            .company-tagline {
                font-size: 10px;
                color: #64748b;
                font-weight: 500;
                margin: 0;
            }

            .header-right {
                text-align: right;
            }

            .document-title {
                font-size: 16px;
                font-weight: 700;
                color: #0f172a;
                margin: 0 0 2px 0;
                text-transform: uppercase;
                letter-spacing: 0.5px;
            }

            .document-subtitle {
                font-size: 10px;
                color: #64748b;
                margin: 0;
            }

            /* Account Information Section */
            .info-section {
                background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
                border-radius: 6px;
                padding: 16px;
                margin-bottom: 20px;
                border: 1px solid #e2e8f0;
            }

            .info-grid {
                display: grid;
                grid-template-columns: repeat(2, 1fr);
                gap: 12px 32px;
            }

            .info-item {
                display: flex;
                flex-direction: column;
            }

            .info-label {
                font-size: 9px;
                font-weight: 600;
                color: #64748b;
                text-transform: uppercase;
                letter-spacing: 0.8px;
                margin-bottom: 4px;
            }

            .info-value {
                font-size: 11px;
                font-weight: 600;
                color: #0f172a;
            }

            /* Statement Summary Boxes */
            .summary-boxes {
                display: grid;
                grid-template-columns: repeat(3, 1fr);
                gap: 12px;
                margin-bottom: 20px;
            }

            .summary-box {
                background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
                border: 2px solid #cbd5e1;
                border-radius: 6px;
                padding: 12px;
                text-align: center;
            }

            .summary-box.opening {
                border-color: #94a3b8;
            }

            .summary-box.closing {
                border-color: #94a3b8;
            }

            .summary-box.movement {
                border-color: #94a3b8;
            }

            .summary-label {
                font-size: 8px;
                font-weight: 600;
                text-transform: uppercase;
                letter-spacing: 0.8px;
                margin-bottom: 4px;
                color: #64748b;
            }

            .summary-amount {
                font-size: 15px;
                font-weight: 700;
                color: #0f172a;
            }

            /* Transactions Section */
            .transactions-section {
                margin-bottom: 32px;
            }

            .section-title {
                font-size: 14px;
                font-weight: 700;
                color: #0f172a;
                margin: 0 0 16px 0;
                padding-bottom: 8px;
                border-bottom: 2px solid #e2e8f0;
                text-transform: uppercase;
                letter-spacing: 0.5px;
            }

            .transactions-table {
                width: 100%;
                border-collapse: separate;
                border-spacing: 0;
                margin-bottom: 20px;
                border: 1px solid #e2e8f0;
                border-radius: 8px;
                overflow: hidden;
            }

            .transactions-table thead {
                background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%);
            }

            .transactions-table th {
                padding: 14px 12px;
                text-align: left;
                font-weight: 700;
                font-size: 9px;
                text-transform: uppercase;
                letter-spacing: 1px;
                color: #ffffff;
                border-bottom: 2px solid #334155;
            }

            .transactions-table th:first-child {
                padding-left: 16px;
            }

            .transactions-table th:last-child {
                padding-right: 16px;
            }

            .transactions-table tbody tr {
                background: #ffffff;
                transition: background-color 0.15s ease;
            }

            .transactions-table tbody tr:nth-child(even) {
                background: #f8fafc;
            }

            .transactions-table tbody tr:hover {
                background: #f1f5f9;
            }

            .transactions-table td {
                padding: 12px;
                border-bottom: 1px solid #e2e8f0;
                font-size: 10px;
                color: #334155;
            }

            .transactions-table td:first-child {
                padding-left: 16px;
            }

            .transactions-table td:last-child {
                padding-right: 16px;
            }

            .transactions-table tbody tr:last-child td {
                border-bottom: none;
            }

            .text-right {
                text-align: right;
            }

            .text-center {
                text-align: center;
            }

            .transaction-date {
                font-weight: 600;
                color: #0f172a;
                white-space: nowrap;
            }

            .transaction-type {
                display: inline-block;
                padding: 4px 8px;
                background: #f1f5f9;
                border-radius: 4px;
                font-size: 9px;
                font-weight: 600;
                color: #475569;
                white-space: nowrap;
            }

            .transaction-from-to {
                color: #475569;
                font-size: 8px;
                max-width: 150px;
                line-height: 1.3;
                word-break: break-word;
            }

            .transaction-description {
                color: #475569;
                max-width: 200px;
                overflow: hidden;
                text-overflow: ellipsis;
            }

            .amount {
                font-weight: 700;
                font-variant-numeric: tabular-nums;
            }

            .debit {
                color: #dc2626;
            }

            .credit {
                color: #10b981;
            }

            .balance {
                font-weight: 700;
                color: #0f172a;
                font-variant-numeric: tabular-nums;
            }

            .empty-state {
                padding: 60px 20px;
                text-align: center;
                color: #94a3b8;
                font-style: italic;
            }

            /* Footer */
            .footer {
                margin-top: 50px;
                padding-top: 24px;
                border-top: 2px solid #e2e8f0;
            }

            .footer-content {
                display: grid;
                grid-template-columns: repeat(2, 1fr);
                gap: 32px;
                margin-bottom: 24px;
            }

            .footer-section h4 {
                font-size: 10px;
                font-weight: 700;
                color: #0f172a;
                margin: 0 0 8px 0;
                text-transform: uppercase;
                letter-spacing: 0.5px;
            }

            .footer-section p {
                font-size: 9px;
                color: #64748b;
                margin: 4px 0;
                line-height: 1.5;
            }

            .footer-legal {
                font-size: 8px;
                color: #94a3b8;
                text-align: center;
                padding-top: 16px;
                border-top: 1px solid #e2e8f0;
                line-height: 1.6;
            }

            .footer-legal p {
                margin: 4px 0;
            }

            /* Print Optimizations */
            @media print {
                .page-container {
                    padding: 10mm;
                }

                .transactions-table tbody tr:hover {
                    background: inherit;
                }

                .transactions-table tbody tr:nth-child(even) {
                    background: #f8fafc;
                }
            }
        </style>
    </head>
    <body>
        <div class="page-container">
            <!-- Header -->
            <div class="header">
                <div class="header-left">
                    <h1 class="logo">Promeys</h1>
                    <p class="company-tagline">Your Trusted Financial Partner</p>
                </div>
                <div class="header-right">
                    <h2 class="document-title">Bank Statement</h2>
                    <p class="document-subtitle">Official Account Statement</p>
                </div>
            </div>

            <!-- Account Information -->
            <div class="info-section">
                <div class="info-grid">
                    <div class="info-item">
                        <div class="info-label">Account Holder</div>
                        <div class="info-value">{{account_name}}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">Account Number</div>
                        <div class="info-value">{{account_number}}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">Statement Period</div>
                        <div class="info-value">{{period_start}} to {{period_end}}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">Statement Reference</div>
                        <div class="info-value">{{reference}}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">Currency</div>
                        <div class="info-value">{{currency}}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">Generated On</div>
                        <div class="info-value">{{generated_date}}</div>
                    </div>
                </div>
            </div>

            <!-- Summary Boxes -->
            <div class="summary-boxes">
                <div class="summary-box opening">
                    <div class="summary-label">Opening Balance</div>
                    <div class="summary-amount">{{opening_balance}}</div>
                </div>
                <div class="summary-box movement">
                    <div class="summary-label">Total Movement</div>
                    <div class="summary-amount">{{total_movement}}</div>
                </div>
                <div class="summary-box closing">
                    <div class="summary-label">Closing Balance</div>
                    <div class="summary-amount">{{closing_balance}}</div>
                </div>
            </div>

            <!-- Transactions -->
            <div class="transactions-section">
                <h3 class="section-title">Transaction History</h3>
                <table class="transactions-table">
                    <thead>
                        <tr>
                            <th>Date</th>
                            <th>Type</th>
                            <th>From/To</th>
                            <th class="text-right">Debit</th>
                            <th class="text-right">Credit</th>
                            <th>Description</th>
                            <th class="text-right">Balance</th>
                        </tr>
                    </thead>
                    <tbody>
                        {{#transactions}}
                        <tr>
                            <td class="transaction-date">{{initiated_at}}</td>
                            <td><span class="transaction-type">{{transaction_type}}</span></td>
                            <td class="transaction-from-to">{{#from_to}}{{from_to}}{{/from_to}}{{^from_to}}-{{/from_to}}</td>
                            <td class="text-right amount debit">{{#is_debit}}{{total_amount}}{{/is_debit}}{{^is_debit}}-{{/is_debit}}</td>
                            <td class="text-right amount credit">{{^is_debit}}{{total_amount}}{{/is_debit}}{{#is_debit}}-{{/is_debit}}</td>
                            <td class="transaction-description">{{#narration}}{{narration}}{{/narration}}{{^narration}}-{{/narration}}</td>
                            <td class="text-right balance">{{balance_after}}</td>
                        </tr>
                        {{/transactions}}
                        {{^transactions}}
                        <tr>
                            <td colspan="7" class="empty-state">No transactions found for this statement period</td>
                        </tr>
                        {{/transactions}}
                    </tbody>
                </table>
            </div>

            <!-- Footer -->
            <div class="footer">
                <div class="footer-content">
                    <div class="footer-section">
                        <h4>Contact Information</h4>
                        <p>Email: support@promeys.com</p>
                        <p>Phone: +234 (0) 800 000 0000</p>
                        <p>Website: www.promeys.com</p>
                    </div>
                    <div class="footer-section">
                        <h4>Important Notice</h4>
                        <p>This is an official computer-generated statement and does not require a signature.</p>
                        <p>Please verify all transactions and report any discrepancies within 30 days.</p>
                    </div>
                </div>
                <div class="footer-legal">
                    <p><strong>Confidential Document:</strong> This statement contains confidential information intended solely for the account holder.</p>
                    <p>&copy; 2025 Promeys Financial Services. All rights reserved. Promeys is a registered financial service provider.</p>
                </div>
            </div>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Statement Generated (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'statement_generated',
    'email',
    'NG',
    'Your Bank Statement is Ready',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Your Bank Statement</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <!-- Header -->
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        
                        <!-- Content -->
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Your Bank Statement</h2>
                                
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Please find attached your bank statement for the period <strong>{{period_start}}</strong> to <strong>{{period_end}}</strong>.
                                </p>
                                
                                <div style="background-color: #F9FAFB; border: 1px solid #E5E7EB; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Account Name</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{account_name}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Account Number</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600; font-family: monospace;">{{account_number}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Statement Reference</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600; font-family: monospace;">{{reference}}</p>
                                            </td>
                                        </tr>
                                    </table>
                                </div>
                                
                                <p style="margin: 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    The PDF statement is attached to this email. Please keep this statement for your records.
                                </p>
                            </td>
                        </tr>
                        
                        <!-- Footer -->
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Subscription Invoice Created Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'invoice_created',
    'email',
    'NG',
    'Subscription',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Subscription</h2>
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    A new invoice has been generated for your subscription.
                                </p>
                                <div style="background-color: #F9FAFB; border: 1px solid #E5E7EB; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Amount Due</span>
                                                <p style="margin: 4px 0 0 0; font-size: 18px; color: #111827; font-weight: 600;">{{total_due_formatted}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Due Date</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{due_at}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Billing Period</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827;">{{billing_period_start}} to {{billing_period_end}}</p>
                                            </td>
                                        </tr>
                                    </table>
                                </div>
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Payment will be automatically attempted from your business wallet.
                                </p>
                                <a href="{{invoice_url}}" style="display: inline-block; padding: 12px 24px; background-color: #3B82F6; color: white; text-decoration: none; border-radius: 4px; font-weight: 500;">View Invoice</a>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Subscription Payment Failed Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'subscription_payment_failed',
    'email',
    'NG',
    'Geo Pay Payment Failed',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Payment Failed</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #d32f2f;">Payment Failed</h2>
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    We were unable to process payment for your Geo Pay subscription invoice.
                                </p>
                                <div style="background-color: #ffebee; border: 1px solid #d32f2f; border-left: 4px solid #d32f2f; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Amount Due</span>
                                                <p style="margin: 4px 0 0 0; font-size: 18px; color: #111827; font-weight: 600;">{{total_due_formatted}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Due Date</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{due_at}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Payment Attempts</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{payment_attempts}}</p>
                                            </td>
                                        </tr>
                                        {{#error_message}}
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #d32f2f; font-weight: 500;">Error</span>
                                                <p style="margin: 4px 0 0 0; font-size: 14px; color: #d32f2f;">{{error_message}}</p>
                                            </td>
                                        </tr>
                                        {{/error_message}}
                                    </table>
                                </div>
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Please fund your business wallet and we will automatically retry payment. Your subscription has been temporarily deactivated.
                                </p>
                                <a href="https://app.promeys.com/fund-wallet" style="display: inline-block; padding: 12px 24px; background-color: #007bff; color: white; text-decoration: none; border-radius: 4px; font-weight: 500;">Fund Wallet</a>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Subscription Billing Reminder Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'subscription_billing_reminder',
    'email',
    'NG',
    'Upcoming Geo Pay Billing',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Billing Reminder</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #ff9800;">Billing Reminder</h2>
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Your Geo Pay subscription will be billed in {{days_until_billing}} day(s).
                                </p>
                                <div style="background-color: #fff3e0; border: 1px solid #ff9800; border-left: 4px solid #ff9800; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Next Billing Date</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{next_billing_date}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Estimated Amount</span>
                                                <p style="margin: 4px 0 0 0; font-size: 18px; color: #111827; font-weight: 600;">{{estimated_amount_formatted}}</p>
                                            </td>
                                        </tr>
                                        {{#wallet_balance}}
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Current Wallet Balance</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{wallet_balance_formatted}}</p>
                                            </td>
                                        </tr>
                                        {{/wallet_balance}}
                                        {{#insufficient_balance}}
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #d32f2f; font-weight: 500;">⚠️ Insufficient Balance</span>
                                                <p style="margin: 4px 0 0 0; font-size: 14px; color: #d32f2f;">Please fund your wallet to avoid service interruption.</p>
                                            </td>
                                        </tr>
                                        {{/insufficient_balance}}
                                    </table>
                                </div>
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Ensure your business wallet has sufficient balance for automatic payment processing.
                                </p>
                                {{#insufficient_balance}}
                                <a href="https://app.promeys.com/fund-wallet" style="display: inline-block; padding: 12px 24px; background-color: #007bff; color: white; text-decoration: none; border-radius: 4px; font-weight: 500;">Fund Wallet Now</a>
                                {{/insufficient_balance}}
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Outstanding Bill Reminder Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'outstanding_bill_reminder',
    'email',
    'NG',
    'Outstanding Payment Reminder - Action Required',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Outstanding Payment Reminder</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #DC2626;">Outstanding Payment Reminder</h2>
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    You have an outstanding invoice that is {{days_overdue}} day(s) overdue. Please settle this payment to avoid service interruption.
                                </p>
                                <div style="background-color: #FEE2E2; border: 1px solid #DC2626; border-left: 4px solid #DC2626; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Amount Unpaid</span>
                                                <p style="margin: 4px 0 0 0; font-size: 20px; color: #DC2626; font-weight: 600;">{{amount_unpaid_formatted}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Due Date</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{due_at}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Days Overdue</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #DC2626; font-weight: 600;">{{days_overdue}} day(s)</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Payment Attempts</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{payment_attempts}}</p>
                                            </td>
                                        </tr>
                                    </table>
                                </div>
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Please fund your business wallet immediately. We will automatically retry payment once sufficient funds are available.
                                </p>
                                <a href="https://app.promeys.com/fund-wallet" style="display: inline-block; padding: 12px 24px; background-color: #DC2626; color: white; text-decoration: none; border-radius: 4px; font-weight: 500; margin-bottom: 16px;">Fund Wallet Now</a>
                                <p style="margin: 16px 0 0 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    <a href="{{invoice_url}}" style="color: #007bff; text-decoration: none;">View Invoice Details</a>
                                </p>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- =====================================================
-- FINANCIAL REPORT EMAIL TEMPLATES
-- =====================================================

-- Balance Sheet Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_balance_sheet',
    'document',
    'NG',
    'Balance Sheet - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Balance Sheet</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Statement of Financial Position (Balance Sheet)</h2>
            <p>As at {{to_date}}</p>
            <p>Period: {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>ASSETS</h2>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th class="amount">Amount</th>
                    </tr>
                </thead>
                <tbody>
                    {{#assets}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td class="amount">{{balance}}</td>
                    </tr>
                    {{/assets}}
                    <tr class="total">
                        <td colspan="2">Total Assets</td>
                        <td class="amount">{{total_assets}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>LIABILITIES</h2>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th class="amount">Amount</th>
                    </tr>
                </thead>
                <tbody>
                    {{#liabilities}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td class="amount">{{balance}}</td>
                    </tr>
                    {{/liabilities}}
                    <tr class="total">
                        <td colspan="2">Total Liabilities</td>
                        <td class="amount">{{total_liabilities}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>EQUITY</h2>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th class="amount">Amount</th>
                    </tr>
                </thead>
                <tbody>
                    {{#equity}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td class="amount">{{balance}}</td>
                    </tr>
                    {{/equity}}
                    <tr class="total">
                        <td colspan="2">Total Equity</td>
                        <td class="amount">{{total_equity}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Income Statement Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_income_statement',
    'document',
    'NG',
    'Income Statement - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Income Statement</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .net-income { font-weight: bold; border-top: 3px double #000; background-color: #e8f5e9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Income Statement (Profit & Loss)</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>REVENUE</h2>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th class="amount">Amount</th>
                    </tr>
                </thead>
                <tbody>
                    {{#revenue}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td class="amount">{{balance}}</td>
                    </tr>
                    {{/revenue}}
                    <tr class="total">
                        <td colspan="2">Total Revenue</td>
                        <td class="amount">{{total_revenue}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>EXPENSES</h2>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th class="amount">Amount</th>
                    </tr>
                </thead>
                <tbody>
                    {{#expenses}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td class="amount">{{balance}}</td>
                    </tr>
                    {{/expenses}}
                    <tr class="total">
                        <td colspan="2">Total Expenses</td>
                        <td class="amount">{{total_expenses}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="section">
            <table>
                <tbody>
                    <tr class="net-income">
                        <td colspan="2"><strong>Net Income (Loss)</strong></td>
                        <td class="amount"><strong>{{net_income}}</strong></td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Trial Balance Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_trial_balance',
    'document',
    'NG',
    'Trial Balance - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Trial Balance</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Trial Balance</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th>Account Type</th>
                        <th class="amount">Debit</th>
                        <th class="amount">Credit</th>
                    </tr>
                </thead>
                <tbody>
                    {{#accounts}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td>{{account_type}}</td>
                        <td class="amount">{{debit_total}}</td>
                        <td class="amount">{{credit_total}}</td>
                    </tr>
                    {{/accounts}}
                    <tr class="total">
                        <td colspan="3">Totals</td>
                        <td class="amount">{{total_debits}}</td>
                        <td class="amount">{{total_credits}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Fee Revenue Analysis Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_fee_revenue_analysis',
    'document',
    'NG',
    'Fee Revenue Analysis - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Fee Revenue Analysis</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Fee Revenue Analysis</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Fee Revenue</td>
                    <td class="amount">{{summary.total_fee_revenue}}</td>
                </tr>
                <tr>
                    <td>Total Fee Expense</td>
                    <td class="amount">{{summary.total_fee_expense}}</td>
                </tr>
                <tr>
                    <td>Net Fee Revenue</td>
                    <td class="amount">{{summary.net_fee_revenue}}</td>
                </tr>
                <tr>
                    <td>Margin Percentage</td>
                    <td class="amount">{{summary.margin_percentage}}%</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Fee Type</h2>
            <table>
                <thead>
                    <tr>
                        <th>Fee Type</th>
                        <th class="amount">Count</th>
                        <th class="amount">Gross Revenue</th>
                        <th class="amount">Fee Expense</th>
                        <th class="amount">Net Revenue</th>
                        <th class="amount">Margin %</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_fee_type}}
                    <tr>
                        <td>{{fee_type}}</td>
                        <td class="amount">{{count}}</td>
                        <td class="amount">{{gross_revenue}}</td>
                        <td class="amount">{{fee_expense}}</td>
                        <td class="amount">{{net_revenue}}</td>
                        <td class="amount">{{margin_percentage}}%</td>
                    </tr>
                    {{/by_fee_type}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Transaction Processing Time Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_transaction_processing_time',
    'document',
    'NG',
    'Transaction Processing Time Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Transaction Processing Time Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Transaction Processing Time Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Overall Summary</h2>
            <table>
                <tr>
                    <td>Average Processing Time</td>
                    <td class="amount">{{overall_summary.average_processing_time}} minutes</td>
                </tr>
                <tr>
                    <td>Median Processing Time</td>
                    <td class="amount">{{overall_summary.median_processing_time}} minutes</td>
                </tr>
                <tr>
                    <td>95th Percentile</td>
                    <td class="amount">{{overall_summary.p95_processing_time}} minutes</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Transaction Type</h2>
            <table>
                <thead>
                    <tr>
                        <th>Transaction Type</th>
                        <th class="amount">Average</th>
                        <th class="amount">Median</th>
                        <th class="amount">P95</th>
                        <th class="amount">Min</th>
                        <th class="amount">Max</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_type}}
                    <tr>
                        <td>{{transaction_type}}</td>
                        <td class="amount">{{average_processing_time}} min</td>
                        <td class="amount">{{median_processing_time}} min</td>
                        <td class="amount">{{p95_processing_time}} min</td>
                        <td class="amount">{{min_processing_time}}</td>
                        <td class="amount">{{max_processing_time}} min</td>
                    </tr>
                    {{/by_type}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Failed Transaction Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_failed_transaction',
    'document',
    'NG',
    'Failed Transaction Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Failed Transaction Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Failed Transaction Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Overview</h2>
            <table>
                <tr>
                    <td>Total Transactions</td>
                    <td class="amount">{{overview.total_transactions}}</td>
                </tr>
                <tr>
                    <td>Failed Transactions</td>
                    <td class="amount">{{overview.failed_count}}</td>
                </tr>
                <tr>
                    <td>Failure Rate</td>
                    <td class="amount">{{overview.failure_rate}}%</td>
                </tr>
                <tr>
                    <td>Total Failed Value</td>
                    <td class="amount">{{overview.total_failed_value}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Failure Reason</h2>
            <table>
                <thead>
                    <tr>
                        <th>Failure Reason</th>
                        <th class="amount">Count</th>
                        <th class="amount">% of Failures</th>
                        <th class="amount">Value Lost</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_reason}}
                    <tr>
                        <td>{{failure_reason}}</td>
                        <td class="amount">{{failed_count}}</td>
                        <td class="amount">{{failure_rate}}%</td>
                        <td class="amount">{{total_failed_value}}</td>
                    </tr>
                    {{/by_reason}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Nostro Account Reconciliation Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_nostro_reconciliation',
    'document',
    'NG',
    'Nostro Account Reconciliation - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Nostro Account Reconciliation</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Nostro Account Reconciliation</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Reconciliations</td>
                    <td class="amount">{{summary.total_reconciliations}}</td>
                </tr>
                <tr>
                    <td>Matched</td>
                    <td class="amount">{{summary.matched_count}}</td>
                </tr>
                <tr>
                    <td>Unmatched</td>
                    <td class="amount">{{summary.unmatched_count}}</td>
                </tr>
                <tr>
                    <td>Match Rate</td>
                    <td class="amount">{{summary.match_rate}}%</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Reconciliations</h2>
            <table>
                <thead>
                    <tr>
                        <th>Reconciliation Date</th>
                        <th>Account Code</th>
                        <th class="amount">GL Balance</th>
                        <th class="amount">Bank Statement Balance</th>
                        <th class="amount">Difference</th>
                        <th>Status</th>
                    </tr>
                </thead>
                <tbody>
                    {{#reconciliations}}
                    <tr>
                        <td>{{reconciliation_date}}</td>
                        <td>{{account_code}}</td>
                        <td class="amount">{{gl_balance}}</td>
                        <td class="amount">{{bank_statement_balance}}</td>
                        <td class="amount">{{difference}}</td>
                        <td>{{status}}</td>
                    </tr>
                    {{/reconciliations}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Chart of Accounts Hierarchy Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_chart_of_accounts_hierarchy',
    'document',
    'NG',
    'Chart of Accounts Hierarchy - {{report_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Chart of Accounts Hierarchy</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Chart of Accounts Hierarchy</h2>
            <p>As of {{report_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Accounts</td>
                    <td>{{summary.total_accounts}}</td>
                </tr>
                <tr>
                    <td>Active Accounts</td>
                    <td>{{summary.active_accounts_count}}</td>
                </tr>
                <tr>
                    <td>Control Accounts</td>
                    <td>{{summary.control_accounts_count}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Accounts by Type</h2>
            {{#accounts_by_type}}
            <h3>{{account_type_name}}</h3>
            <table>
                <thead>
                    <tr>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th>Level</th>
                        <th>Control Account</th>
                        <th>Active</th>
                    </tr>
                </thead>
                <tbody>
                    {{#accounts}}
                    <tr>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td>{{level}}</td>
                        <td>{{is_control_account}}</td>
                        <td>{{is_active}}</td>
                    </tr>
                    {{/accounts}}
                </tbody>
            </table>
            {{/accounts_by_type}}
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Cash Flow Statement Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_cash_flow',
    'document',
    'NG',
    'Cash Flow Statement - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Cash Flow Statement</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Statement of Cash Flows</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Operating Activities</h2>
            <table>
                <tr>
                    <td>Profit Before Tax</td>
                    <td class="amount">{{operating_activities.profit_before_tax}}</td>
                </tr>
                {{#operating_activities.adjustments}}
                <tr>
                    <td>{{description}}</td>
                    <td class="amount">{{amount}}</td>
                </tr>
                {{/operating_activities.adjustments}}
                <tr class="total">
                    <td>Net Cash from Operating Activities</td>
                    <td class="amount">{{operating_activities.net_cash_from_operating_activities}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Investing Activities</h2>
            <table>
                {{#investing_activities.items}}
                <tr>
                    <td>{{description}}</td>
                    <td class="amount">{{amount}}</td>
                </tr>
                {{/investing_activities.items}}
                <tr class="total">
                    <td>Net Cash from Investing Activities</td>
                    <td class="amount">{{investing_activities.net_cash_from_investing_activities}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Financing Activities</h2>
            <table>
                {{#financing_activities.items}}
                <tr>
                    <td>{{description}}</td>
                    <td class="amount">{{amount}}</td>
                </tr>
                {{/financing_activities.items}}
                <tr class="total">
                    <td>Net Cash from Financing Activities</td>
                    <td class="amount">{{financing_activities.net_cash_from_financing_activities}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <table>
                <tr>
                    <td>Net Increase in Cash</td>
                    <td class="amount">{{net_increase_in_cash}}</td>
                </tr>
                <tr>
                    <td>Cash at Beginning of Period</td>
                    <td class="amount">{{cash_at_beginning_of_period}}</td>
                </tr>
                <tr class="total">
                    <td>Cash at End of Period</td>
                    <td class="amount">{{cash_at_end_of_period}}</td>
                </tr>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- GL Detail Report Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_gl_detail',
    'document',
    'NG',
    'GL Detail Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>GL Detail Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; font-size: 10px; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>General Ledger Detail Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <table>
                <thead>
                    <tr>
                        <th>Entry Date</th>
                        <th>Posting Date</th>
                        <th>Entry Number</th>
                        <th>Reference</th>
                        <th>Account Code</th>
                        <th>Account Name</th>
                        <th>Narration</th>
                        <th class="amount">Debit</th>
                        <th class="amount">Credit</th>
                    </tr>
                </thead>
                <tbody>
                    {{#transactions}}
                    <tr>
                        <td>{{entry_date}}</td>
                        <td>{{posting_date}}</td>
                        <td>{{entry_number}}</td>
                        <td>{{reference}}</td>
                        <td>{{account_code}}</td>
                        <td>{{account_name}}</td>
                        <td>{{narration}}</td>
                        <td class="amount">{{debit_amount}}</td>
                        <td class="amount">{{credit_amount}}</td>
                    </tr>
                    {{/transactions}}
                    <tr class="total">
                        <td colspan="7">Totals</td>
                        <td class="amount">{{total_debit}}</td>
                        <td class="amount">{{total_credit}}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Total Transactions: {{total_transactions}}</p>
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Transaction Volume Report Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_transaction_volume',
    'document',
    'NG',
    'Transaction Volume Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Transaction Volume Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Transaction Volume Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Overall Summary</h2>
            <table>
                <tr>
                    <td>Transaction Type</td>
                    <td>{{overall_summary.transaction_type}}</td>
                </tr>
                <tr>
                    <td>Total Count</td>
                    <td class="amount">{{overall_summary.count}}</td>
                </tr>
                <tr>
                    <td>Total Amount</td>
                    <td class="amount">{{overall_summary.total_amount}}</td>
                </tr>
                <tr>
                    <td>Average Amount</td>
                    <td class="amount">{{overall_summary.avg_amount}}</td>
                </tr>
                <tr>
                    <td>Success Rate</td>
                    <td class="amount">{{overall_summary.success_rate}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Transaction Type</h2>
            <table>
                <thead>
                    <tr>
                        <th>Transaction Type</th>
                        <th class="amount">Count</th>
                        <th class="amount">Total Amount</th>
                        <th class="amount">Average Amount</th>
                        <th class="amount">Completed</th>
                        <th class="amount">Failed</th>
                        <th class="amount">Success Rate</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_type}}
                    <tr>
                        <td>{{transaction_type}}</td>
                        <td class="amount">{{count}}</td>
                        <td class="amount">{{total_amount}}</td>
                        <td class="amount">{{avg_amount}}</td>
                        <td class="amount">{{completed_count}}</td>
                        <td class="amount">{{failed_count}}</td>
                        <td class="amount">{{success_rate}}</td>
                    </tr>
                    {{/by_type}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- GL Reconciliation Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_gl_reconciliation',
    'document',
    'NG',
    'GL Reconciliation Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>GL Reconciliation Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>General Ledger Reconciliation Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Customer Wallets</h2>
            <table>
                <tr>
                    <td>GL Account Code</td>
                    <td>{{customer_wallets.gl_account_code}}</td>
                </tr>
                <tr>
                    <td>GL Account Name</td>
                    <td>{{customer_wallets.gl_account_name}}</td>
                </tr>
                <tr>
                    <td>GL Balance</td>
                    <td class="amount">{{customer_wallets.gl_balance}}</td>
                </tr>
                <tr>
                    <td>Sub-Ledger Balance</td>
                    <td class="amount">{{customer_wallets.sub_ledger_balance}}</td>
                </tr>
                <tr>
                    <td>Variance</td>
                    <td class="amount">{{customer_wallets.variance}}</td>
                </tr>
                <tr>
                    <td>Status</td>
                    <td>{{#customer_wallets.is_balanced}}Balanced{{/customer_wallets.is_balanced}}{{^customer_wallets.is_balanced}}Unbalanced{{/customer_wallets.is_balanced}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Business Wallets</h2>
            <table>
                <tr>
                    <td>GL Account Code</td>
                    <td>{{business_wallets.gl_account_code}}</td>
                </tr>
                <tr>
                    <td>GL Account Name</td>
                    <td>{{business_wallets.gl_account_name}}</td>
                </tr>
                <tr>
                    <td>GL Balance</td>
                    <td class="amount">{{business_wallets.gl_balance}}</td>
                </tr>
                <tr>
                    <td>Sub-Ledger Balance</td>
                    <td class="amount">{{business_wallets.sub_ledger_balance}}</td>
                </tr>
                <tr>
                    <td>Variance</td>
                    <td class="amount">{{business_wallets.variance}}</td>
                </tr>
                <tr>
                    <td>Status</td>
                    <td>{{#business_wallets.is_balanced}}Balanced{{/business_wallets.is_balanced}}{{^business_wallets.is_balanced}}Unbalanced{{/business_wallets.is_balanced}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <table>
                <tr>
                    <td>Overall Status</td>
                    <td>{{#is_balanced}}Balanced{{/is_balanced}}{{^is_balanced}}Unbalanced{{/is_balanced}}</td>
                </tr>
                <tr>
                    <td>Total Variance</td>
                    <td class="amount">{{total_variance}}</td>
                </tr>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Active User Report Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_active_user',
    'document',
    'NG',
    'Active User Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Active User Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Active User Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Active Users</td>
                    <td class="amount">{{total_active_users}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Activity Level</h2>
            <table>
                <thead>
                    <tr>
                        <th>Activity Level</th>
                        <th class="amount">User Count</th>
                        <th class="amount">Total Transaction Value</th>
                        <th class="amount">Avg Transaction Count</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_activity_level}}
                    <tr>
                        <td>{{activity_level}}</td>
                        <td class="amount">{{user_count}}</td>
                        <td class="amount">{{total_transaction_value}}</td>
                        <td class="amount">{{avg_transaction_count}}</td>
                    </tr>
                    {{/by_activity_level}}
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>Top Users</h2>
            <table>
                <thead>
                    <tr>
                        <th>User ID</th>
                        <th class="amount">Transaction Count</th>
                        <th class="amount">Total Value</th>
                        <th>Last Transaction Date</th>
                    </tr>
                </thead>
                <tbody>
                    {{#top_users}}
                    <tr>
                        <td>{{user_id}}</td>
                        <td class="amount">{{transaction_count}}</td>
                        <td class="amount">{{total_value}}</td>
                        <td>{{last_transaction_date}}</td>
                    </tr>
                    {{/top_users}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Business Performance Report Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_business_performance',
    'document',
    'NG',
    'Business Performance Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Business Performance Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>Business Performance Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Businesses</td>
                    <td class="amount">{{total_businesses}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>Invoice Summary</h2>
            <table>
                <tr>
                    <td>Total Invoices</td>
                    <td class="amount">{{invoice_summary.total_invoices}}</td>
                </tr>
                <tr>
                    <td>Paid Invoices</td>
                    <td class="amount">{{invoice_summary.paid_invoices}}</td>
                </tr>
                <tr>
                    <td>Pending Invoices</td>
                    <td class="amount">{{invoice_summary.pending_invoices}}</td>
                </tr>
                <tr>
                    <td>Total Amount Due</td>
                    <td class="amount">{{invoice_summary.total_amount_due}}</td>
                </tr>
                <tr>
                    <td>Total Amount Paid</td>
                    <td class="amount">{{invoice_summary.total_amount_paid}}</td>
                </tr>
                <tr>
                    <td>Collection Rate</td>
                    <td class="amount">{{invoice_summary.collection_rate}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Subscription Type</h2>
            <table>
                <thead>
                    <tr>
                        <th>Subscription Type</th>
                        <th class="amount">Count</th>
                        <th class="amount">Total MRR</th>
                        <th class="amount">Active</th>
                        <th class="amount">Inactive</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_subscription_type}}
                    <tr>
                        <td>{{subscription_type}}</td>
                        <td class="amount">{{count}}</td>
                        <td class="amount">{{total_mrr}}</td>
                        <td class="amount">{{active_count}}</td>
                        <td class="amount">{{inactive_count}}</td>
                    </tr>
                    {{/by_subscription_type}}
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>Top Businesses</h2>
            <table>
                <thead>
                    <tr>
                        <th>Business ID</th>
                        <th>Subscription Status</th>
                        <th class="amount">Monthly Fee</th>
                        <th class="amount">Total Paid</th>
                        <th class="amount">Invoice Count</th>
                    </tr>
                </thead>
                <tbody>
                    {{#top_businesses}}
                    <tr>
                        <td>{{business_id}}</td>
                        <td>{{subscription_status}}</td>
                        <td class="amount">{{monthly_fee}}</td>
                        <td class="amount">{{total_paid}}</td>
                        <td class="amount">{{invoice_count}}</td>
                    </tr>
                    {{/top_businesses}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- GeoPay Transaction Report Document Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES (
    generate_ulid(),
    'financial_report_document_geopay_transaction',
    'document',
    'NG',
    'GeoPay Transaction Report - {{from_date}} to {{to_date}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>GeoPay Transaction Report</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 0; padding: 20px; color: #333; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #000; padding-bottom: 20px; }
            .header h1 { margin: 0 0 5px 0; font-size: 24px; }
            .header p { margin: 5px 0; color: #666; }
            .section { margin: 30px 0; }
            .section h2 { font-size: 18px; margin: 0 0 15px 0; padding-bottom: 5px; border-bottom: 1px solid #ddd; }
            table { width: 100%; border-collapse: collapse; margin: 10px 0; }
            th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
            th { font-weight: 600; background-color: #f5f5f5; }
            .amount { text-align: right; }
            .total { font-weight: bold; border-top: 2px solid #000; background-color: #f9f9f9; }
            .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; text-align: center; color: #666; font-size: 12px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>Promeys Limited</h1>
            <h2>GeoPay Transaction Report</h2>
            <p>For the period {{from_date}} to {{to_date}}</p>
            <p>Currency: {{currency}}</p>
        </div>

        <div class="section">
            <h2>Summary</h2>
            <table>
                <tr>
                    <td>Total Transactions</td>
                    <td class="amount">{{total_transactions}}</td>
                </tr>
                <tr>
                    <td>Total Amount</td>
                    <td class="amount">{{total_amount}}</td>
                </tr>
            </table>
        </div>

        <div class="section">
            <h2>By Location</h2>
            <table>
                <thead>
                    <tr>
                        <th>Location Name</th>
                        <th class="amount">Transaction Count</th>
                        <th class="amount">Total Amount</th>
                        <th class="amount">Unique Users</th>
                    </tr>
                </thead>
                <tbody>
                    {{#by_location}}
                    <tr>
                        <td>{{location_name}}</td>
                        <td class="amount">{{transaction_count}}</td>
                        <td class="amount">{{total_amount}}</td>
                        <td class="amount">{{unique_users}}</td>
                    </tr>
                    {{/by_location}}
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>Recent Transactions</h2>
            <table>
                <thead>
                    <tr>
                        <th>Reference</th>
                        <th>Sender ID</th>
                        <th>Recipient ID</th>
                        <th class="amount">Amount</th>
                        <th>Status</th>
                        <th>Location</th>
                        <th>Initiated At</th>
                    </tr>
                </thead>
                <tbody>
                    {{#recent_transactions}}
                    <tr>
                        <td>{{reference}}</td>
                        <td>{{sender_id}}</td>
                        <td>{{recipient_id}}</td>
                        <td class="amount">{{amount}}</td>
                        <td>{{status}}</td>
                        <td>{{location_name}}</td>
                        <td>{{initiated_at}}</td>
                    </tr>
                    {{/recent_transactions}}
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated on {{generated_date}}</p>
            <p>Reference: {{reference}}</p>
            <p>© Promeys. All rights reserved.</p>
        </div>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Financial Report Email Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
)
VALUES
(
    generate_ulid(),
    'financial_report_email',
    'email',
    'NG',
    'Promeys™ {{report_type}}',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Your Financial Report</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <!-- Header -->
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>

                        <!-- Content -->
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Your Financial Report is Ready</h2>

                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Your <strong>{{report_type}}</strong> for the period <strong>{{from_date}}</strong> to <strong>{{to_date}}</strong> has been generated and is attached to this email.
                                </p>

                                <div style="background-color: #F9FAFB; border: 1px solid #E5E7EB; border-radius: 6px; padding: 20px; margin-bottom: 24px;">
                                    <table width="100%" cellpadding="0" cellspacing="0">
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Report Type</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{report_type}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Reporting Period</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{from_date}} to {{to_date}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 12px;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Currency</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600;">{{currency}}</p>
                                            </td>
                                        </tr>
                                        <tr>
                                            <td style="padding-bottom: 0;">
                                                <span style="font-size: 14px; color: #6B7280; font-weight: 500;">Report Reference</span>
                                                <p style="margin: 4px 0 0 0; font-size: 16px; color: #111827; font-weight: 600; font-family: monospace;">{{reference}}</p>
                                            </td>
                                        </tr>
                                    </table>
                                </div>

                                <p style="margin: 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    The PDF report is attached to this email. Please keep this report for your records and compliance purposes.
                                </p>
                            </td>
                        </tr>

                        <!-- Footer -->
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- =====================================================
-- AUTH NOTIFICATION TEMPLATES
-- =====================================================

-- Email Verification Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'email_verification',
    'email',
    'NG',
    'Verify Your Email Address',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Verify Your Email</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Verify Your Email Address</h2>
                                
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Hi {{name}},
                                </p>
                                
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Thank you for signing up. Please verify your email address by clicking the button below:
                                </p>
                                
                                <div style="text-align: center; margin-bottom: 24px;">
                                    <a href="{{verification_link}}" style="display: inline-block; padding: 14px 28px; background-color: #3B82F6; color: white; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px;">Verify Email Address</a>
                                </div>
                                
                                <p style="margin: 0 0 16px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Or copy and paste this link into your browser:
                                </p>
                                
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #3B82F6; word-break: break-all;">
                                    {{verification_link}}
                                </p>
                                
                                <div style="background-color: #FEF3C7; border: 1px solid #F59E0B; border-radius: 6px; padding: 16px; margin-bottom: 24px;">
                                    <p style="margin: 0; font-size: 14px; color: #92400E; line-height: 1.5;">
                                        <strong>Important:</strong> This link will expire in 24 hours for security reasons.
                                    </p>
                                </div>
                                
                                <p style="margin: 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    If you did not create an account, you can safely ignore this email.
                                </p>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- Password Reset Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'password_reset',
    'email',
    'NG',
    'Reset Your Password',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Reset Your Password</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Reset Your Password</h2>
                                
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    We received a request to reset your password. Click the button below to set a new password:
                                </p>
                                
                                <div style="text-align: center; margin-bottom: 24px;">
                                    <a href="{{reset_link}}" style="display: inline-block; padding: 14px 28px; background-color: #3B82F6; color: white; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px;">Reset Password</a>
                                </div>
                                
                                <p style="margin: 0 0 16px 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    Or copy and paste this link into your browser:
                                </p>
                                
                                <p style="margin: 0 0 24px 0; font-size: 14px; color: #3B82F6; word-break: break-all;">
                                    {{reset_link}}
                                </p>
                                
                                <div style="background-color: #FEE2E2; border: 1px solid #DC2626; border-radius: 6px; padding: 16px; margin-bottom: 24px;">
                                    <p style="margin: 0; font-size: 14px; color: #991B1B; line-height: 1.5;">
                                        <strong>Security Notice:</strong> This link will expire in 15 minutes. If you did not request a password reset, please ignore this email or contact support if you have concerns.
                                    </p>
                                </div>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- OTP Email (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'otp_verification',
    'email',
    'NG',
    'Your Verification Code',
    '<!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Your Verification Code</title>
    </head>
    <body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, ''Segoe UI'', Roboto, ''Helvetica Neue'', Arial, sans-serif; background-color: #F3F4F6;">
        <table width="100%" cellpadding="0" cellspacing="0" style="background-color: #F3F4F6; padding: 40px 20px;">
            <tr>
                <td align="center">
                    <table width="600" cellpadding="0" cellspacing="0" style="background-color: #FFFFFF; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);">
                        <tr>
                            <td style="padding: 32px; background-color: #FFFFFF; border-bottom: 1px solid #E5E7EB;">
                                <h1 style="margin: 0; font-size: 24px; font-weight: 600; color: #111827;">Promeys</h1>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 32px;">
                                <h2 style="margin: 0 0 16px 0; font-size: 20px; font-weight: 600; color: #111827;">Your Verification Code</h2>
                                
                                <p style="margin: 0 0 24px 0; font-size: 16px; color: #374151; line-height: 1.5;">
                                    Use the following code to complete your verification:
                                </p>
                                
                                <div style="background-color: #F3F4F6; border-radius: 8px; padding: 24px; text-align: center; margin-bottom: 24px;">
                                    <span style="font-family: monospace; font-size: 32px; font-weight: 700; letter-spacing: 8px; color: #111827;">{{otp_code}}</span>
                                </div>
                                
                                <div style="background-color: #FEF3C7; border: 1px solid #F59E0B; border-radius: 6px; padding: 16px; margin-bottom: 24px;">
                                    <p style="margin: 0; font-size: 14px; color: #92400E; line-height: 1.5;">
                                        <strong>Important:</strong> This code will expire in 5 minutes. Do not share this code with anyone.
                                    </p>
                                </div>
                                
                                <p style="margin: 0; font-size: 14px; color: #6B7280; line-height: 1.5;">
                                    If you did not request this code, you can safely ignore this email.
                                </p>
                            </td>
                        </tr>
                        <tr>
                            <td style="padding: 24px 32px; background-color: #F9FAFB; border-top: 1px solid #E5E7EB;">
                                <p style="margin: 0 0 8px 0; font-size: 12px; color: #6B7280; line-height: 1.5;">
                                    This is an automated message. Please do not reply to this email.
                                </p>
                                <p style="margin: 0; font-size: 12px; color: #9CA3AF;">
                                    © Promeys. All rights reserved.
                                </p>
                            </td>
                        </tr>
                    </table>
                </td>
            </tr>
        </table>
    </body>
    </html>',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- OTP SMS Template (Nigeria)
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES 
(
    generate_ulid(),
    'otp_verification_sms',
    'sms',
    'NG',
    NULL,
    'Your Promeys verification code is: {{otp_code}}. Valid for 5 minutes. Do not share this code with anyone.',
    TRUE,
    'system@promeys'
)
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- =====================================================

-- NOTE: Subscription payment posting is now handled in the CBS layer
-- The operations layer should not directly call post_journal_entry
-- Instead, subscription payments should be processed through CBS commands/handlers

-- =====================================================
-- INQUIRY (business discovery purchase intent)
-- =====================================================

CREATE TABLE inquiry (
    id VARCHAR(255) PRIMARY KEY,
    requester_id VARCHAR(255) NOT NULL,
    requester_type VARCHAR(20) NOT NULL CHECK (requester_type IN ('customer', 'business')),
    requester_phone VARCHAR(32),
    requester_email VARCHAR(320),
    target_business_id VARCHAR(255) NOT NULL,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    amount DECIMAL(12,2),
    currency VARCHAR(3) DEFAULT 'NGN',
    status VARCHAR(20) DEFAULT 'pending'
        CHECK (status IN ('pending', 'viewed', 'closed', 'cancelled', 'expired')),
    metadata JSONB DEFAULT '{}',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_inquiry_target_business
        FOREIGN KEY (target_business_id) REFERENCES business(id)
);

CREATE INDEX idx_inquiry_requester ON inquiry(requester_id, requester_type);
CREATE INDEX idx_inquiry_target ON inquiry(target_business_id);
CREATE INDEX idx_inquiry_status ON inquiry(status);
CREATE INDEX idx_inquiry_created_at ON inquiry(created_at DESC);
CREATE INDEX idx_inquiry_expires_at ON inquiry(expires_at) WHERE status IN ('pending', 'viewed');

-- =====================================================
-- ACTIVITY LOG TABLE
-- =====================================================
-- Application-level audit log for tracking non-database events like login,
-- security events, and business actions

CREATE TABLE activity_log (
    id BIGSERIAL PRIMARY KEY,
    action VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'INFO' CHECK (severity IN ('INFO', 'WARNING', 'CRITICAL')),
    actor_id VARCHAR(255),
    actor_type VARCHAR(50),
    target_id VARCHAR(255),
    target_type VARCHAR(100),
    description TEXT NOT NULL,
    ip_address INET,
    user_agent TEXT,
    request_id VARCHAR(255),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_activity_log_action ON activity_log(action);
CREATE INDEX idx_activity_log_severity ON activity_log(severity);
CREATE INDEX idx_activity_log_actor ON activity_log(actor_id, actor_type);
CREATE INDEX idx_activity_log_target ON activity_log(target_id, target_type);
CREATE INDEX idx_activity_log_created_at ON activity_log(created_at DESC);
CREATE INDEX idx_activity_log_request_id ON activity_log(request_id);

-- Composite indexes for date range queries with filters
CREATE INDEX idx_activity_log_date_action ON activity_log(created_at DESC, action);
CREATE INDEX idx_activity_log_date_severity ON activity_log(created_at DESC, severity);

COMMENT ON TABLE activity_log IS 'Application-level audit log for tracking non-database events like login, security events, and business actions';

-- =====================================================
-- ACTION REQUEST TABLE (Maker-Checker Workflow)
-- =====================================================
-- Tracks privileged actions requiring dual control approval

CREATE TABLE action_request (
    id BIGSERIAL PRIMARY KEY,
    request_id VARCHAR(255) UNIQUE NOT NULL,
    action_id VARCHAR(100) NOT NULL,
    module VARCHAR(50) NOT NULL CHECK (module IN ('banking', 'operations', 'admin', 'engineering', 'compliance', 'risk')),
    description TEXT NOT NULL,
    risk_class VARCHAR(20) NOT NULL CHECK (risk_class IN ('low', 'medium', 'high', 'critical')),

    -- Maker (submitter)
    maker_id VARCHAR(255) NOT NULL,
    maker_email VARCHAR(255) NOT NULL,
    maker_roles JSONB DEFAULT '[]',
    submitted_at TIMESTAMPTZ DEFAULT NOW(),
    step_up_verified BOOLEAN DEFAULT FALSE,

    -- Checker (approver) - may be null if pending
    checker_id VARCHAR(255),
    checker_email VARCHAR(255),
    checker_roles JSONB DEFAULT '[]',
    decided_at TIMESTAMPTZ,

    -- Target and payload
    target_type VARCHAR(100) NOT NULL,
    target_id VARCHAR(255),
    before_state JSONB,
    after_state JSONB,

    -- Reason and metadata
    reason_code VARCHAR(100) NOT NULL,
    reason_text TEXT NOT NULL,
    request_ip INET NOT NULL,
    request_id_header VARCHAR(255),
    user_agent TEXT,

    -- SLA and escalation
    sla_minutes INTEGER NOT NULL DEFAULT 60,
    sla_breach_at TIMESTAMPTZ,
    escalated_to VARCHAR(255),
    escalated_at TIMESTAMPTZ,

    -- Status
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'declined', 'expired', 'cancelled', 'in_progress')),
    failure_reason TEXT,

    -- Effect tracking
    effect_applied BOOLEAN DEFAULT FALSE,
    effect_applied_at TIMESTAMPTZ,
    effect_error TEXT,

    -- Metadata
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Foreign keys
    CONSTRAINT fk_action_request_maker FOREIGN KEY (maker_id) REFERENCES admin(id),
    CONSTRAINT fk_action_request_checker FOREIGN KEY (checker_id) REFERENCES admin(id)
);

-- Indexes
CREATE INDEX idx_action_request_status ON action_request(status);
CREATE INDEX idx_action_request_action_id ON action_request(action_id);
CREATE INDEX idx_action_request_module ON action_request(module);
CREATE INDEX idx_action_request_maker ON action_request(maker_id);
CREATE INDEX idx_action_request_checker ON action_request(checker_id) WHERE checker_id IS NOT NULL;
CREATE INDEX idx_action_request_target ON action_request(target_type, target_id);
CREATE INDEX idx_action_request_risk_class ON action_request(risk_class);
CREATE INDEX idx_action_request_sla_breach ON action_request(sla_breach_at) WHERE sla_breach_at IS NOT NULL AND status = 'pending';
CREATE INDEX idx_action_request_created_at ON action_request(created_at DESC);

-- Composite indexes for common query patterns
CREATE INDEX idx_action_request_pending_checker ON action_request(status, checker_id) WHERE status = 'pending';
CREATE INDEX idx_action_request_maker_status ON action_request(maker_id, status);

-- Trigger for updated_at
CREATE TRIGGER trg_action_request_updated_at
    BEFORE UPDATE ON action_request
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE action_request IS 'Maker-checker workflow for privileged actions requiring dual control approval';

-- =====================================================
-- COMPLIANCE TABLES (AML, SANCTIONS, FRAUD)
-- =====================================================

-- AML Alerts table for anti-money laundering alerts
CREATE TABLE aml_alert (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    alert_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    transaction_id VARCHAR(255),
    amount DECIMAL(38, 18),
    currency VARCHAR(10),
    rule_triggered VARCHAR(100) NOT NULL,
    rule_description TEXT NOT NULL,
    evidence JSONB DEFAULT '{}',
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'investigating', 'cleared', 'escalated')),
    assigned_to VARCHAR(255),
    assigned_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    resolution TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_aml_alert_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT fk_aml_alert_assigned FOREIGN KEY (assigned_to) REFERENCES admin(id)
);

CREATE INDEX idx_aml_alert_status ON aml_alert(status);
CREATE INDEX idx_aml_alert_severity ON aml_alert(severity);
CREATE INDEX idx_aml_alert_customer ON aml_alert(customer_id);
CREATE INDEX idx_aml_alert_assigned ON aml_alert(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_aml_alert_created_at ON aml_alert(created_at DESC);
CREATE INDEX idx_aml_alert_status_severity ON aml_alert(status, severity);

CREATE TRIGGER trg_aml_alert_updated_at
    BEFORE UPDATE ON aml_alert
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE aml_alert IS 'Anti-money laundering alerts generated by transaction monitoring rules';

-- Sanctions screening hits table
CREATE TABLE sanctions_hit (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    screening_type VARCHAR(50) NOT NULL CHECK (screening_type IN ('customer', 'transaction', 'beneficiary')),
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    transaction_id VARCHAR(255),
    list_name VARCHAR(100) NOT NULL, -- OFAC, UN, EU, HMT, etc.
    matched_name VARCHAR(255) NOT NULL,
    match_score DECIMAL(5, 2) NOT NULL, -- 0.00 to 100.00
    match_type VARCHAR(20) NOT NULL CHECK (match_type IN ('exact', 'fuzzy', 'phonetic')),
    entity_type VARCHAR(20) NOT NULL CHECK (entity_type IN ('individual', 'entity', 'vessel', 'aircraft')),
    sanctions_program VARCHAR(100),
    sanctions_country VARCHAR(100),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'cleared', 'confirmed')),
    cleared_by VARCHAR(255),
    cleared_at TIMESTAMPTZ,
    clearance_reason TEXT,
    evidence JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_sanctions_hit_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT fk_sanctions_hit_cleared FOREIGN KEY (cleared_by) REFERENCES admin(id)
);

CREATE INDEX idx_sanctions_hit_status ON sanctions_hit(status);
CREATE INDEX idx_sanctions_hit_customer ON sanctions_hit(customer_id);
CREATE INDEX idx_sanctions_hit_list ON sanctions_hit(list_name);
CREATE INDEX idx_sanctions_hit_score ON sanctions_hit(match_score DESC);
CREATE INDEX idx_sanctions_hit_created_at ON sanctions_hit(created_at DESC);

CREATE TRIGGER trg_sanctions_hit_updated_at
    BEFORE UPDATE ON sanctions_hit
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE sanctions_hit IS 'Sanctions screening hits from OFAC, UN, EU, and other watchlists';

-- Fraud alerts table
CREATE TABLE fraud_alert (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    alert_type VARCHAR(50) NOT NULL CHECK (alert_type IN ('velocity', 'amount', 'location', 'device', 'pattern', 'account_takeover')),
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    transaction_id VARCHAR(255),
    wallet_id VARCHAR(255),
    amount DECIMAL(38, 18),
    currency VARCHAR(10),
    risk_score DECIMAL(5, 2) NOT NULL, -- 0.00 to 100.00
    risk_factors TEXT[] DEFAULT '{}',
    description TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'investigating', 'blocked', 'cleared', 'escalated')),
    assigned_to VARCHAR(255),
    assigned_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    resolution TEXT,
    evidence JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_fraud_alert_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT fk_fraud_alert_assigned FOREIGN KEY (assigned_to) REFERENCES admin(id)
    -- Note: wallet_id intentionally has no FK constraint as wallet is in banking module
);

CREATE INDEX idx_fraud_alert_status ON fraud_alert(status);
CREATE INDEX idx_fraud_alert_severity ON fraud_alert(severity);
CREATE INDEX idx_fraud_alert_customer ON fraud_alert(customer_id);
CREATE INDEX idx_fraud_alert_assigned ON fraud_alert(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_fraud_alert_created_at ON fraud_alert(created_at DESC);
CREATE INDEX idx_fraud_alert_status_severity ON fraud_alert(status, severity);

CREATE TRIGGER trg_fraud_alert_updated_at
    BEFORE UPDATE ON fraud_alert
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE fraud_alert IS 'Fraud detection alerts from velocity checks, device fingerprinting, and behavioral analysis';

-- =====================================================
-- KYC REVIEW QUEUE TABLE
-- =====================================================

CREATE TABLE kyc_review (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    customer_email VARCHAR(255),
    current_tier INTEGER NOT NULL CHECK (current_tier IN (1, 2, 3)),
    requested_tier INTEGER NOT NULL CHECK (requested_tier IN (1, 2, 3)),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_review', 'approved', 'rejected')),
    priority VARCHAR(20) NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high')),
    submitted_data JSONB DEFAULT '{}',
    submitted_at TIMESTAMPTZ DEFAULT NOW(),
    assigned_to VARCHAR(255),
    assigned_at TIMESTAMPTZ,
    reviewed_by VARCHAR(255),
    reviewed_at TIMESTAMPTZ,
    review_comments TEXT,
    sla_breach_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_kyc_review_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT fk_kyc_review_assigned FOREIGN KEY (assigned_to) REFERENCES admin(id),
    CONSTRAINT fk_kyc_review_reviewer FOREIGN KEY (reviewed_by) REFERENCES admin(id)
);

CREATE INDEX idx_kyc_review_status ON kyc_review(status);
CREATE INDEX idx_kyc_review_customer ON kyc_review(customer_id);
CREATE INDEX idx_kyc_review_assigned ON kyc_review(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_kyc_review_priority ON kyc_review(priority);
CREATE INDEX idx_kyc_review_created_at ON kyc_review(created_at DESC);
CREATE INDEX idx_kyc_review_sla ON kyc_review(sla_breach_at) WHERE sla_breach_at IS NOT NULL AND status IN ('pending', 'in_review');

CREATE TRIGGER trg_kyc_review_updated_at
    BEFORE UPDATE ON kyc_review
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE kyc_review IS 'KYC tier upgrade review queue for compliance team';

-- =====================================================
-- NDPR / PRIVACY TABLES
-- =====================================================

-- Data Subject Rights (DSR) requests table
CREATE TABLE dsr_request (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    request_type VARCHAR(50) NOT NULL CHECK (request_type IN ('access', 'rectification', 'erasure', 'restriction', 'portability')),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'fulfilled', 'rejected', 'escalated')),
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    customer_email VARCHAR(255),
    description TEXT NOT NULL,
    priority VARCHAR(20) NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high')),
    sla_deadline TIMESTAMPTZ NOT NULL, -- NDPR: 30 days to fulfill
    submitted_at TIMESTAMPTZ DEFAULT NOW(),
    submitted_via VARCHAR(20) NOT NULL CHECK (submitted_via IN ('web', 'email', 'phone', 'in_person')),
    assigned_to VARCHAR(255),
    assigned_at TIMESTAMPTZ,
    resolution TEXT,
    resolved_at TIMESTAMPTZ,
    resolved_by VARCHAR(255),
    data_exported_at TIMESTAMPTZ,
    export_url TEXT,
    evidence JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_dsr_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT fk_dsr_assigned FOREIGN KEY (assigned_to) REFERENCES admin(id),
    CONSTRAINT fk_dsr_resolved FOREIGN KEY (resolved_by) REFERENCES admin(id)
);

CREATE INDEX idx_dsr_status ON dsr_request(status);
CREATE INDEX idx_dsr_customer ON dsr_request(customer_id);
CREATE INDEX idx_dsr_assigned ON dsr_request(assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_dsr_type ON dsr_request(request_type);
CREATE INDEX idx_dsr_priority ON dsr_request(priority);
CREATE INDEX idx_dsr_sla ON dsr_request(sla_deadline);
CREATE INDEX idx_dsr_created_at ON dsr_request(created_at DESC);

CREATE TRIGGER trg_dsr_updated_at
    BEFORE UPDATE ON dsr_request
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE dsr_request IS 'Data Subject Rights requests under NDPR (30-day SLA)';

-- Consent records table
CREATE TABLE consent_record (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    customer_id VARCHAR(255) NOT NULL,
    consent_type VARCHAR(50) NOT NULL CHECK (consent_type IN ('marketing', 'analytics', 'third_party', 'data_processing')),
    granted BOOLEAN NOT NULL DEFAULT FALSE,
    granted_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    version VARCHAR(20) NOT NULL DEFAULT '1.0',
    policy_uri TEXT,
    policy_content_sha256 VARCHAR(64),
    ip_address INET,
    user_agent TEXT,
    consent_form JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_consent_customer FOREIGN KEY (customer_id) REFERENCES customer(id),
    CONSTRAINT uq_consent_customer_type UNIQUE (customer_id, consent_type)
);

CREATE INDEX idx_consent_customer ON consent_record(customer_id);
CREATE INDEX idx_consent_type ON consent_record(consent_type);
CREATE INDEX idx_consent_granted ON consent_record(granted);

CREATE TRIGGER trg_consent_updated_at
    BEFORE UPDATE ON consent_record
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE consent_record IS 'Customer consent records for NDPR compliance';

-- Data breach records table
CREATE TABLE data_breach (
    id VARCHAR(255) PRIMARY KEY DEFAULT generate_ulid(),
    incident_date TIMESTAMPTZ NOT NULL,
    discovery_date TIMESTAMPTZ NOT NULL,
    detection_method VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    status VARCHAR(20) NOT NULL DEFAULT 'investigating' CHECK (status IN ('investigating', 'contained', 'resolved')),
    affected_records BIGINT NOT NULL DEFAULT 0,
    affected_customers BIGINT NOT NULL DEFAULT 0,
    data_types TEXT[] DEFAULT '{}',
    description TEXT NOT NULL,
    root_cause TEXT NOT NULL,
    remediation TEXT,
    reported_to_ndpc TIMESTAMPTZ, -- Nigerian Data Protection Commission
    reported_to_customers TIMESTAMPTZ,
    resolution_notes TEXT,
    evidence JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_data_breach_status ON data_breach(status);
CREATE INDEX idx_data_breach_severity ON data_breach(severity);
CREATE INDEX idx_data_breach_incident_date ON data_breach(incident_date DESC);
CREATE INDEX idx_data_breach_reported_ndpc ON data_breach(reported_to_ndpc) WHERE reported_to_ndpc IS NULL;

CREATE TRIGGER trg_data_breach_updated_at
    BEFORE UPDATE ON data_breach
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE data_breach IS 'Data breach records for NDPR compliance (must report to NDPC within 72 hours if high risk)';

-- Privacy policy text lives in immutable object storage; consent_record.policy_uri / policy_content_sha256 reference the agreed blob.

-- =====================================================
-- SEED DATA - NOTIFICATION TEMPLATES
-- =====================================================

-- Default notification templates for common events (aligned with notification_template schema).
INSERT INTO notification_template (
    id,
    template_name,
    template_type,
    country,
    subject,
    body_template,
    is_active,
    created_by
) VALUES
(generate_ulid(), 'welcome', 'in_app', 'NG', 'Welcome to Promeys', 'Welcome {{first_name}}! Your account has been created.', TRUE, 'system@promeys'),
(generate_ulid(), 'transaction_success', 'email', 'NG', 'Transaction Completed', 'Your {{transaction_type}} of {{currency}} {{amount}} was successful. Reference: {{reference}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'transaction_failed', 'email', 'NG', 'Transaction Failed', 'Your {{transaction_type}} of {{currency}} {{amount}} failed. Reason: {{reason}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'kyc_approved', 'in_app', 'NG', 'KYC Approved', 'Congratulations {{first_name}}! Your KYC verification has been approved. Your new tier: {{tier}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'kyc_rejected', 'in_app', 'NG', 'KYC Update Required', 'Hi {{first_name}}, your KYC verification needs attention. Reason: {{reason}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'low_balance', 'push', 'NG', 'Low Balance Alert', 'Low Balance: {{currency}} {{balance}}', TRUE, 'system@promeys'),
(generate_ulid(), 'password_changed', 'email', 'NG', 'Password Changed', 'Your password was changed on {{date}}. If you did not make this change, please contact support immediately.', TRUE, 'system@promeys'),
(generate_ulid(), 'login_alert', 'email', 'NG', 'New Login Detected', 'A new login was detected on {{date}} from {{device}}. If this was not you, please secure your account.', TRUE, 'system@promeys'),
(generate_ulid(), 'account_frozen', 'email', 'NG', 'Account Frozen', 'Your wallet has been frozen. Reason: {{reason}}. Please contact support for assistance.', TRUE, 'system@promeys'),
(generate_ulid(), 'lien_placed', 'email', 'NG', 'Lien Placed on Wallet', 'A lien of {{currency}} {{amount}} has been placed on your wallet. Reason: {{reason}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'funding_received', 'in_app', 'NG', 'Funding Received', 'You received {{currency}} {{amount}}. New balance: {{balance}}.', TRUE, 'system@promeys'),
(generate_ulid(), 'schedule_executed', 'email', 'NG', 'Scheduled Transaction Completed', 'Your scheduled {{transaction_type}} of {{currency}} {{amount}} was executed successfully.', TRUE, 'system@promeys'),
(generate_ulid(), 'default_notification', 'in_app', 'NG', 'Notification', 'Hello {{name}}, you have a new notification.', TRUE, 'system@promeys')
ON CONFLICT (template_name, template_type, country) DO NOTHING;

-- =====================================================
-- CUSTOMER ACTIVITY AND KYC TABLES
-- =====================================================

-- Customer Activity Log - tracks customer actions for audit and support
CREATE TABLE customer_activity (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL REFERENCES customer(id) ON DELETE CASCADE,
    activity_type VARCHAR(50) NOT NULL,
    description TEXT,
    metadata JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_customer_activity_customer_id ON customer_activity(customer_id);
CREATE INDEX idx_customer_activity_created_at ON customer_activity(created_at);

-- KYC Documents Required - tracks requested documents for KYC verification
CREATE TABLE kyc_documents_required (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL REFERENCES customer(id) ON DELETE CASCADE,
    doc_type VARCHAR(50) NOT NULL,
    reason TEXT,
    requested_by VARCHAR(255),
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(customer_id, doc_type)
);

CREATE INDEX idx_kyc_docs_required_customer_id ON kyc_documents_required(customer_id);
CREATE INDEX idx_kyc_docs_required_status ON kyc_documents_required(status);

-- KYC Documents Submitted - tracks documents uploaded by customers
CREATE TABLE kyc_documents_submitted (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL REFERENCES customer(id) ON DELETE CASCADE,
    doc_type VARCHAR(50) NOT NULL,
    document_url TEXT,
    verified_by VARCHAR(255),
    verified_at TIMESTAMPTZ,
    status VARCHAR(20) DEFAULT 'pending',
    rejection_reason TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_kyc_docs_submitted_customer_id ON kyc_documents_submitted(customer_id);

-- KYC Verification Log - tracks KYC verification events
CREATE TABLE kyc_verification (
    id BIGSERIAL PRIMARY KEY,
    customer_id VARCHAR(255) NOT NULL REFERENCES customer(id) ON DELETE CASCADE,
    verification_type VARCHAR(50) NOT NULL,
    verified_by VARCHAR(255),
    verified_at TIMESTAMPTZ DEFAULT NOW(),
    notes TEXT
);

CREATE INDEX idx_kyc_verification_customer_id ON kyc_verification(customer_id);

-- =====================================================
-- END OF OPERATIONS SYSTEM MIGRATION
-- =====================================================


