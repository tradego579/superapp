-- 支付管理表（与 GORM AutoMigrate 兼容，使用 idx_<table>_<column> 命名唯一索引）

CREATE TABLE IF NOT EXISTS pay_channels (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    code VARCHAR(64) NOT NULL,
    channel_type VARCHAR(32),
    config JSONB DEFAULT '{}',
    fee_rate NUMERIC(5,4) DEFAULT 0,
    status SMALLINT DEFAULT 1,
    sort INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pay_channels_code ON pay_channels(code);

CREATE TABLE IF NOT EXISTS pay_transactions (
    id BIGSERIAL PRIMARY KEY,
    transaction_no VARCHAR(64) NOT NULL,
    channel_id BIGINT,
    channel_code VARCHAR(64),
    order_no VARCHAR(64),
    user_id BIGINT,
    amount NUMERIC(12,2) NOT NULL,
    fee_amount NUMERIC(12,2) DEFAULT 0,
    currency VARCHAR(8) DEFAULT 'CNY',
    payment_method VARCHAR(32),
    third_party_no VARCHAR(128),
    status VARCHAR(16) DEFAULT 'pending',
    paid_at TIMESTAMPTZ,
    notify_payload JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pay_transactions_transaction_no ON pay_transactions(transaction_no);
CREATE INDEX IF NOT EXISTS idx_pay_transactions_order_no ON pay_transactions(order_no);
CREATE INDEX IF NOT EXISTS idx_pay_transactions_status ON pay_transactions(status);

CREATE TABLE IF NOT EXISTS pay_refunds (
    id BIGSERIAL PRIMARY KEY,
    refund_no VARCHAR(64) NOT NULL,
    transaction_no VARCHAR(64) NOT NULL,
    order_no VARCHAR(64),
    amount NUMERIC(12,2) NOT NULL,
    reason VARCHAR(255),
    status VARCHAR(16) DEFAULT 'pending',
    operator_id BIGINT,
    approved_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    third_party_no VARCHAR(128),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pay_refunds_refund_no ON pay_refunds(refund_no);
CREATE INDEX IF NOT EXISTS idx_pay_refunds_transaction_no ON pay_refunds(transaction_no);

CREATE TABLE IF NOT EXISTS pay_settlements (
    id BIGSERIAL PRIMARY KEY,
    batch_no VARCHAR(64) NOT NULL,
    total_amount NUMERIC(14,2) DEFAULT 0,
    total_count INT DEFAULT 0,
    status VARCHAR(16) DEFAULT 'pending',
    settled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pay_settlements_batch_no ON pay_settlements(batch_no);

CREATE TABLE IF NOT EXISTS pay_settlement_details (
    id BIGSERIAL PRIMARY KEY,
    settlement_id BIGINT NOT NULL,
    transaction_no VARCHAR(64),
    merchant_id BIGINT,
    amount NUMERIC(12,2) NOT NULL,
    fee NUMERIC(12,2) DEFAULT 0,
    tax NUMERIC(12,2) DEFAULT 0,
    status VARCHAR(16) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pay_settlement_details_settlement_id ON pay_settlement_details(settlement_id);

CREATE TABLE IF NOT EXISTS pay_invoices (
    id BIGSERIAL PRIMARY KEY,
    invoice_no VARCHAR(64) NOT NULL,
    type VARCHAR(16),
    title VARCHAR(128),
    tax_no VARCHAR(32),
    amount NUMERIC(12,2) NOT NULL,
    email VARCHAR(128),
    order_no VARCHAR(64),
    status VARCHAR(16) DEFAULT 'pending',
    pdf_url VARCHAR(255),
    issued_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pay_invoices_invoice_no ON pay_invoices(invoice_no);

CREATE TABLE IF NOT EXISTS pay_reconciliations (
    id BIGSERIAL PRIMARY KEY,
    channel_id BIGINT,
    reconcile_date DATE NOT NULL,
    total_count INT DEFAULT 0,
    total_amount NUMERIC(14,2) DEFAULT 0,
    matched_count INT DEFAULT 0,
    unmatched_count INT DEFAULT 0,
    status VARCHAR(16) DEFAULT 'pending',
    file_url VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
