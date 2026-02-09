-- =====================================================
-- PROMEYS OPERATIONS SYSTEM - DOWN MIGRATION
-- =====================================================
-- Reverses 000002_operations_system.up.sql
-- Drop in reverse order of creation

-- Drop action request (maker-checker)
DROP TRIGGER IF EXISTS trg_action_request_updated_at ON action_request;
DROP TABLE IF EXISTS action_request CASCADE;

-- Drop NDPR / Privacy tables (created after action_request)
DROP TRIGGER IF EXISTS trg_data_breach_updated_at ON data_breach;
DROP TABLE IF EXISTS data_breach CASCADE;

DROP TRIGGER IF EXISTS trg_consent_updated_at ON consent_record;
DROP TABLE IF EXISTS consent_record CASCADE;

DROP TRIGGER IF EXISTS trg_dsr_updated_at ON dsr_request;
DROP TABLE IF EXISTS dsr_request CASCADE;

-- Drop KYC review queue
DROP TRIGGER IF EXISTS trg_kyc_review_updated_at ON kyc_review;
DROP TABLE IF EXISTS kyc_review CASCADE;

-- Drop compliance tables (AML, Sanctions, Fraud)
DROP TRIGGER IF EXISTS trg_fraud_alert_updated_at ON fraud_alert;
DROP TABLE IF EXISTS fraud_alert CASCADE;

DROP TRIGGER IF EXISTS trg_sanctions_hit_updated_at ON sanctions_hit;
DROP TABLE IF EXISTS sanctions_hit CASCADE;

DROP TRIGGER IF EXISTS trg_aml_alert_updated_at ON aml_alert;
DROP TABLE IF EXISTS aml_alert CASCADE;

-- Drop activity log
DROP TABLE IF EXISTS inquiry CASCADE;

DROP TABLE IF EXISTS activity_log CASCADE;

-- Drop service inbox/outbox
DROP TRIGGER IF EXISTS trg_service_inbox_updated_at ON service_inbox;
DROP TRIGGER IF EXISTS trg_service_outbox_updated_at ON service_outbox;
DROP TABLE IF EXISTS service_inbox CASCADE;
DROP TABLE IF EXISTS service_outbox CASCADE;

-- Drop notification preferences
DROP TRIGGER IF EXISTS trg_notification_preference_updated_at ON notification_preference;
DROP TABLE IF EXISTS notification_preference CASCADE;

-- Drop notification log
DROP TRIGGER IF EXISTS trg_notification_log_updated_at ON notification_log;
DROP TABLE IF EXISTS notification_log CASCADE;

-- Drop notification template
DROP TRIGGER IF EXISTS trg_notification_template_updated_at ON notification_template;
DROP TABLE IF EXISTS notification_template CASCADE;

-- Drop push token
DROP TRIGGER IF EXISTS trg_push_token_updated_at ON push_token;
DROP TABLE IF EXISTS push_token CASCADE;

-- Drop subscription tables
DROP TRIGGER IF EXISTS trg_subscription_updated_at ON subscription;
DROP TRIGGER IF EXISTS trg_subscription_payment_updated_at ON subscription_payment;
DROP TABLE IF EXISTS subscription_payment CASCADE;
DROP TABLE IF EXISTS subscription CASCADE;

-- Drop fee rule table (fee_config lives in banking migration 000001)
DROP TRIGGER IF EXISTS trg_fee_rule_updated_at ON fee_rule;
DROP TABLE IF EXISTS fee_rule CASCADE;

-- generate_ulid() used by plan, notification_template, polygon, etc.
DROP FUNCTION IF EXISTS generate_ulid();

-- Drop role permission tables
DROP TRIGGER IF EXISTS trg_role_permission_updated_at ON role_permission;
DROP TRIGGER IF EXISTS trg_admin_role_updated_at ON admin_role;
DROP TRIGGER IF EXISTS trg_permission_updated_at ON permission;
DROP TRIGGER IF EXISTS trg_role_updated_at ON role;
DROP TABLE IF EXISTS role_permission CASCADE;
DROP TABLE IF EXISTS admin_role CASCADE;
DROP TABLE IF EXISTS permission CASCADE;
DROP TABLE IF EXISTS role CASCADE;

-- Drop polygon tables
DROP TRIGGER IF EXISTS trg_polygon_pricing_config_updated_at ON polygon_pricing_config;
DROP TRIGGER IF EXISTS trg_polygon_verification_request_updated_at ON polygon_verification_request;
DROP TRIGGER IF EXISTS trg_polygon_verification_updated_at ON polygon_verification;
DROP TRIGGER IF EXISTS trg_joint_updated_at ON joint;
DROP TRIGGER IF EXISTS trg_polygon_approval_updated_at ON polygon_approval;
DROP TRIGGER IF EXISTS trg_polygon_updated_at ON polygon;
DROP TABLE IF EXISTS polygon_verification_request CASCADE;
DROP TABLE IF EXISTS polygon_verification CASCADE;
DROP TABLE IF EXISTS polygon_pricing_config CASCADE;
DROP TABLE IF EXISTS joint CASCADE;
DROP TABLE IF EXISTS polygon_approval CASCADE;
DROP TABLE IF EXISTS polygon_history CASCADE;
DROP TABLE IF EXISTS polygon CASCADE;

-- Drop token table
DROP TRIGGER IF EXISTS trg_token_updated_at ON token;
DROP TABLE IF EXISTS token CASCADE;

-- Drop direct debit
DROP TRIGGER IF EXISTS trg_mandate_updated_at ON mandate;
DROP TABLE IF EXISTS mandate CASCADE;

-- Drop session
DROP TRIGGER IF EXISTS trg_session_updated_at ON session;
DROP TABLE IF EXISTS session CASCADE;

-- Drop product/inventory tables
DROP TRIGGER IF EXISTS trg_sales_summary_updated_at ON sales_summary;
DROP TRIGGER IF EXISTS trg_product_movement_updated_at ON product_movement;
DROP TRIGGER IF EXISTS trg_product_updated_at ON product;
DROP TABLE IF EXISTS sales_summary CASCADE;
DROP TABLE IF EXISTS product_movement CASCADE;
DROP TABLE IF EXISTS product CASCADE;

-- Drop plan table
DROP TRIGGER IF EXISTS trg_plan_updated_at ON plan;
DROP TABLE IF EXISTS plan CASCADE;

-- Drop popularity/featured business tables
DROP TRIGGER IF EXISTS trg_top_business_updated_at ON top_business;
DROP TRIGGER IF EXISTS trg_featured_business_updated_at ON featured_business;
DROP TABLE IF EXISTS top_business CASCADE;
DROP TABLE IF EXISTS popularity_log CASCADE;
DROP TABLE IF EXISTS featured_business CASCADE;

-- Drop user management tables
DROP TRIGGER IF EXISTS trg_business_search_vector ON business;
DROP FUNCTION IF EXISTS update_business_search_vector();
DROP FUNCTION IF EXISTS search_businesses(TEXT, vector, TEXT, VARCHAR, INTEGER, INTEGER);

DROP TRIGGER IF EXISTS trg_business_hash_password ON business;
DROP TRIGGER IF EXISTS trg_business_updated_at ON business;
DROP TRIGGER IF EXISTS trg_business_holding_updated_at ON business_holding;
DROP TRIGGER IF EXISTS trg_customer_hash_password ON customer;
DROP TRIGGER IF EXISTS trg_customer_updated_at ON customer;
DROP TRIGGER IF EXISTS trg_admin_hash_password ON admin;
DROP TRIGGER IF EXISTS trg_admin_updated_at ON admin;

DROP FUNCTION IF EXISTS compare_password(TEXT, TEXT);
DROP FUNCTION IF EXISTS hash_password();

DROP TABLE IF EXISTS customer CASCADE;
DROP TABLE IF EXISTS business CASCADE;
DROP TABLE IF EXISTS business_holding CASCADE;
DROP TABLE IF EXISTS admin CASCADE;

-- Note: Keep extensions as they may be used by other migrations
-- DROP EXTENSION IF EXISTS "pg_trgm";
-- DROP EXTENSION IF EXISTS "btree_gist";
-- DROP EXTENSION IF EXISTS "pgcrypto";
-- DROP EXTENSION IF EXISTS "postgis";
-- DROP EXTENSION IF EXISTS "uuid-ossp";
