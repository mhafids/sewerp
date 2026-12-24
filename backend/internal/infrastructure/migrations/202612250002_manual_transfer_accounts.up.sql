CREATE TABLE IF NOT EXISTS billing.payment_gateway_accounts (
    id UUID PRIMARY KEY,
    gateway_id UUID NOT NULL REFERENCES billing.payment_gateways(id) ON DELETE CASCADE,
    account_number VARCHAR(60) NOT NULL,
    account_holder VARCHAR(150) NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_pg_accounts_gateway
    ON billing.payment_gateway_accounts(gateway_id, sort_order, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_bil_pg_accounts_primary
    ON billing.payment_gateway_accounts(is_primary) WHERE is_primary = TRUE;

-- Move old website-settings bank accounts into the manual-transfer gateways.
DO $$
DECLARE
    acc RECORD;
    gw_id UUID;
    new_id UUID;
    primary_taken BOOLEAN := FALSE;
    norm TEXT;
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'supporting' AND table_name = 'site_bank_accounts') THEN
        FOR acc IN
            SELECT * FROM supporting.site_bank_accounts
            ORDER BY sort_order ASC, created_at ASC
        LOOP
            norm := LOWER(TRIM(acc.bank_name));
            gw_id := NULL;

            SELECT pg.id INTO gw_id
            FROM billing.payment_gateways pg
            WHERE pg.provider = 'Manual Transfer'
              AND pg.channel_type = 'bank_transfer'
              AND (
                  LOWER(pg.name) = norm
                  OR (norm LIKE '%bca%' AND pg.name = 'Bank BCA')
                  OR (norm LIKE '%mandiri%' AND pg.name = 'Bank Mandiri')
                  OR (norm ~ '(^|[^a-z])bri([^a-z]|$)' AND pg.name = 'Bank BRI')
                  OR (norm ~ '(^|[^a-z])bni([^a-z]|$)' AND pg.name = 'Bank BNI')
                  OR (norm LIKE '%bsi%' AND pg.name = 'Bank BSI')
                  OR (norm LIKE '%btn%' AND pg.name = 'Bank BTN')
                  OR (norm LIKE '%cimb%' AND pg.name = 'Bank CIMB Niaga')
                  OR (norm LIKE '%danamon%' AND pg.name = 'Bank Danamon')
                  OR (norm LIKE '%permata%' AND pg.name = 'Bank Permata')
                  OR (norm LIKE '%ocbc%' AND pg.name = 'Bank OCBC')
                  OR (norm LIKE '%panin%' AND pg.name = 'Bank Panin')
                  OR (norm LIKE '%mega%' AND pg.name = 'Bank Mega')
                  OR (norm LIKE '%maybank%' AND pg.name = 'Bank Maybank Indonesia')
                  OR (norm LIKE '%jago%' AND pg.name = 'Bank Jago')
                  OR (norm LIKE '%seabank%' AND pg.name = 'SeaBank Indonesia')
              )
            ORDER BY CASE WHEN LOWER(pg.name) = norm THEN 0 ELSE 1 END, pg.name ASC
            LIMIT 1;

            IF gw_id IS NULL THEN
                new_id := gen_random_uuid();
                INSERT INTO billing.payment_gateways (
                    id, name, provider, channel_type, status, environment, is_prod_ready,
                    description, fee_type, fee_bearer, settlement_sla, instructions,
                    encrypted_dek, kek_version, created_at, updated_at
                ) VALUES (
                    new_id, acc.bank_name, 'Manual Transfer', 'bank_transfer', 'active', 'production', TRUE,
                    'Transfer manual ke rekening ' || acc.bank_name || '.',
                    'none', 'merchant', 'Verifikasi Manual', 'Transfer ke rekening perusahaan lalu unggah bukti transfer.',
                    '', 1, NOW(), NOW()
                );
                gw_id := new_id;
            END IF;

            new_id := gen_random_uuid();
            INSERT INTO billing.payment_gateway_accounts (
                id, gateway_id, account_number, account_holder, is_primary, is_active, sort_order, created_at, updated_at
            ) VALUES (
                new_id, gw_id, acc.account_number, acc.account_holder,
                (NOT primary_taken AND acc.is_active),
                acc.is_active, acc.sort_order, acc.created_at, acc.updated_at
            );
            IF NOT primary_taken AND acc.is_active THEN
                primary_taken := TRUE;
            END IF;
        END LOOP;
    END IF;
END $$;

DROP TABLE IF EXISTS supporting.site_bank_accounts;

-- Endpoint policies for manual-transfer account management + public read.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'GET', '/api/v1/billing/payment-gateways/manual-transfer-accounts', NULL, TRUE),
    (gen_random_uuid(), 'GET', '/api/v1/billing/payment-gateways/:id/accounts', 'api.billing.gateway.read', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/billing/payment-gateways/:id/accounts', 'api.billing.gateway.write', FALSE),
    (gen_random_uuid(), 'PATCH', '/api/v1/billing/payment-gateways/:id/accounts/:account_id', 'api.billing.gateway.write', FALSE),
    (gen_random_uuid(), 'DELETE', '/api/v1/billing/payment-gateways/:id/accounts/:account_id', 'api.billing.gateway.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
