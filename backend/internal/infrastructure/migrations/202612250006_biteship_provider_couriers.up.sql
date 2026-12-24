-- Biteship is a provider, not a courier. Available Biteship couriers become
-- normal master couriers with provider = 'biteship'.
ALTER TABLE fulfillment.couriers
    ADD COLUMN IF NOT EXISTS provider VARCHAR(40) NOT NULL DEFAULT 'internal',
    ADD COLUMN IF NOT EXISTS external_courier_code VARCHAR(60) NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_ffl_couriers_provider_external
    ON fulfillment.couriers(provider, LOWER(external_courier_code))
    WHERE external_courier_code <> '' AND deleted_at IS NULL;

DO $$
DECLARE
    old_courier_id UUID;
    srec RECORD;
    target_courier_id UUID;
    ext_code TEXT;
    target_code TEXT;
    alias_code TEXT;
    existing_service_id UUID;
BEGIN
    SELECT id INTO old_courier_id FROM fulfillment.couriers WHERE code = 'BITESHIP' LIMIT 1;
    IF old_courier_id IS NULL THEN
        RETURN;
    END IF;

    FOR srec IN
        SELECT * FROM fulfillment.courier_services
        WHERE courier_id = old_courier_id AND deleted_at IS NULL
        ORDER BY created_at ASC
    LOOP
        ext_code := LOWER(TRIM(srec.external_courier_code));
        IF ext_code = '' THEN
            CONTINUE;
        END IF;
        alias_code := CASE ext_code
            WHEN 'jne' THEN 'JNE'
            WHEN 'jnt' THEN 'JNT'
            WHEN 'sicepat' THEN 'SCP'
            WHEN 'anteraja' THEN 'ANA'
            WHEN 'ninja' THEN 'NIN'
            WHEN 'grab' THEN 'GRB'
            WHEN 'gojek' THEN 'GOS'
            ELSE NULL
        END;

        target_courier_id := NULL;
        IF alias_code IS NOT NULL THEN
            SELECT id INTO target_courier_id FROM fulfillment.couriers
            WHERE code = alias_code AND deleted_at IS NULL LIMIT 1;
        END IF;
        IF target_courier_id IS NULL THEN
            SELECT id INTO target_courier_id FROM fulfillment.couriers
            WHERE provider = 'biteship' AND LOWER(external_courier_code) = ext_code AND deleted_at IS NULL LIMIT 1;
        END IF;
        IF target_courier_id IS NULL THEN
            target_code := UPPER(REGEXP_REPLACE(ext_code, '[^a-zA-Z0-9]', '', 'g'));
            IF LENGTH(target_code) < 2 THEN target_code := 'BTS' || target_code; END IF;
            target_code := LEFT(target_code, 16);
            BEGIN
                INSERT INTO fulfillment.couriers (
                    id, code, name, type, status, logo_url, provider, external_courier_code,
                    encrypted_dek, kek_version, created_at, updated_at
                ) VALUES (
                    gen_random_uuid(), target_code, INITCAP(REPLACE(ext_code, '_', ' ')),
                    CASE WHEN srec.service_type IN ('instant','same_day') THEN 'instant'
                         WHEN srec.service_type = 'cargo' THEN 'cargo'
                         ELSE 'regular' END,
                    'active', NULL, 'biteship', ext_code, '', 1, NOW(), NOW()
                ) ON CONFLICT (code) DO NOTHING;
            EXCEPTION WHEN unique_violation THEN
                NULL;
            END;
            SELECT id INTO target_courier_id FROM fulfillment.couriers
            WHERE code = target_code AND deleted_at IS NULL LIMIT 1;
        END IF;
        IF target_courier_id IS NULL THEN
            CONTINUE;
        END IF;

        UPDATE fulfillment.couriers
        SET provider = 'biteship', external_courier_code = ext_code,
            updated_at = COALESCE(updated_at, NOW())
        WHERE id = target_courier_id;

        -- Reassign shipments pointing at the old BITESHIP courier.
        UPDATE fulfillment.courier_shipments
        SET courier_id = target_courier_id, updated_at = NOW()
        WHERE courier_id = old_courier_id AND service_id = srec.id;

        -- Merge service into target courier by external service code / code.
        SELECT id INTO existing_service_id FROM fulfillment.courier_services
        WHERE courier_id = target_courier_id AND deleted_at IS NULL
          AND (
              (integration_provider = 'biteship' AND LOWER(external_service_code) = LOWER(srec.external_service_code))
              OR UPPER(code) = UPPER(COALESCE(NULLIF(srec.external_service_code, ''), srec.code))
          )
        LIMIT 1;

        IF existing_service_id IS NOT NULL AND existing_service_id <> srec.id THEN
            UPDATE fulfillment.courier_shipments
            SET service_id = existing_service_id, updated_at = NOW()
            WHERE service_id = srec.id;
            UPDATE fulfillment.courier_services
            SET integration_provider = 'biteship',
                external_courier_code = ext_code,
                external_service_code = COALESCE(NULLIF(srec.external_service_code, ''), srec.external_service_code),
                external_status = CASE WHEN srec.external_status = 'unknown' THEN external_status ELSE srec.external_status END,
                updated_at = NOW()
            WHERE id = existing_service_id;
            DELETE FROM fulfillment.courier_services WHERE id = srec.id;
        ELSE
            UPDATE fulfillment.courier_services
            SET courier_id = target_courier_id,
                code = UPPER(LEFT(COALESCE(NULLIF(srec.external_service_code, ''), srec.code), 24)),
                integration_provider = 'biteship',
                external_courier_code = ext_code,
                updated_at = NOW()
            WHERE id = srec.id;
        END IF;
    END LOOP;

    -- Move any remaining shipments by courier only, if any.
    UPDATE fulfillment.courier_shipments cs
    SET courier_id = c.id, updated_at = NOW()
    FROM fulfillment.courier_services csvc
    JOIN fulfillment.couriers c ON c.provider = 'biteship'
        AND LOWER(c.external_courier_code) = LOWER(csvc.external_courier_code)
    WHERE cs.courier_id = old_courier_id AND cs.service_id = csvc.id;

    DELETE FROM fulfillment.courier_services WHERE courier_id = old_courier_id;
    IF NOT EXISTS (SELECT 1 FROM fulfillment.courier_shipments WHERE courier_id = old_courier_id) THEN
        DELETE FROM fulfillment.couriers WHERE id = old_courier_id;
    ELSE
        UPDATE fulfillment.couriers SET status = 'inactive', updated_at = NOW() WHERE id = old_courier_id;
    END IF;
END $$;
