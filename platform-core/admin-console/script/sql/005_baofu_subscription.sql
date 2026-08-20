-- 宝付银行卡按月订阅相关表
-- psql ... -f 005_baofu_subscription.sql

-- C 端用户银行卡协议（宝付 protocol_no）
CREATE TABLE IF NOT EXISTS app_bank_protocols (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    protocol_no VARCHAR(128) NOT NULL,
    bank_code VARCHAR(32),
    bank_name VARCHAR(64),
    card_tail VARCHAR(8),
    id_holder VARCHAR(64),
    mobile_mask VARCHAR(20),
    status SMALLINT DEFAULT 1, -- 1 有效 0 已解绑
    bound_at TIMESTAMPTZ DEFAULT NOW(),
    unbound_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_app_bank_protocols_protocol_no ON app_bank_protocols(protocol_no);
CREATE INDEX IF NOT EXISTS idx_app_bank_protocols_user_id ON app_bank_protocols(user_id);

-- 会员订阅（按月代扣）
CREATE TABLE IF NOT EXISTS app_member_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plan_id BIGINT,
    plan_code VARCHAR(64),
    protocol_id BIGINT, -- fk app_bank_protocols.id
    status VARCHAR(16) NOT NULL DEFAULT 'trial', -- trial/active/cancelled/expired
    trial_end_at TIMESTAMPTZ,
    current_period_end TIMESTAMPTZ,
    next_charge_at TIMESTAMPTZ,
    renew_amount NUMERIC(12,2) NOT NULL DEFAULT 0,
    cancel_at TIMESTAMPTZ,
    last_charge_at TIMESTAMPTZ,
    last_order_no VARCHAR(64),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_member_subs_user ON app_member_subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_app_member_subs_next ON app_member_subscriptions(next_charge_at) WHERE status IN ('trial','active');

-- 种子：宝付渠道
INSERT INTO pay_channels (name, code, channel_type, config, fee_rate, status, sort)
SELECT '宝付协议支付', 'baofu', 'bank_protocol', '{"product":"protocol_pay","billing":"monthly"}'::jsonb, 0, 1, 10
WHERE NOT EXISTS (SELECT 1 FROM pay_channels WHERE code = 'baofu');
