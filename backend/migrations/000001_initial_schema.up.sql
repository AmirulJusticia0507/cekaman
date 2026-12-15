-- CekAman initial schema. Target: PostgreSQL 17.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_sub TEXT UNIQUE,
    email_hash BYTEA,
    encrypted_phone BYTEA,
    reputation_score INTEGER NOT NULL DEFAULT 0 CHECK (reputation_score >= 0),
    role TEXT NOT NULL DEFAULT 'USER' CHECK (role IN ('USER', 'MODERATOR', 'ADMIN')),
    is_banned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE entities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL CHECK (entity_type IN ('BANK_ACCOUNT', 'EWALLET', 'PHONE_WA', 'URL_DOMAIN')),
    normalized_value TEXT NOT NULL CHECK (length(normalized_value) > 0),
    provider_code TEXT,
    reported_account_name TEXT,
    risk_level TEXT NOT NULL DEFAULT 'YELLOW' CHECK (risk_level IN ('GREEN', 'YELLOW', 'RED')),
    is_trusted BOOLEAN NOT NULL DEFAULT FALSE,
    verified_report_count INTEGER NOT NULL DEFAULT 0 CHECK (verified_report_count >= 0),
    total_loss_reported BIGINT NOT NULL DEFAULT 0 CHECK (total_loss_reported >= 0),
    scam_categories TEXT[] NOT NULL DEFAULT '{}',
    last_reported_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT entities_identity_unique UNIQUE NULLS NOT DISTINCT (entity_type, provider_code, normalized_value)
);

CREATE INDEX entities_type_risk_idx ON entities (entity_type, risk_level);
CREATE INDEX entities_normalized_trgm_idx ON entities USING GIN (normalized_value gin_trgm_ops);

CREATE TABLE scam_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL REFERENCES entities(id) ON DELETE RESTRICT,
    reporter_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    incident_date DATE,
    loss_amount BIGINT NOT NULL DEFAULT 0 CHECK (loss_amount >= 0),
    scam_category TEXT NOT NULL CHECK (length(scam_category) > 0),
    chronology TEXT NOT NULL CHECK (length(btrim(chronology)) > 0),
    evidence_urls JSONB NOT NULL CHECK (CASE WHEN jsonb_typeof(evidence_urls) = 'array' THEN jsonb_array_length(evidence_urls) > 0 ELSE FALSE END),
    moderation_status TEXT NOT NULL DEFAULT 'PENDING' CHECK (moderation_status IN ('PENDING', 'APPROVED', 'REJECTED')),
    evidence_verified BOOLEAN NOT NULL DEFAULT FALSE,
    moderator_id UUID REFERENCES users(id) ON DELETE SET NULL,
    moderator_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT scam_reports_evidence_verified_moderated CHECK (NOT evidence_verified OR (moderation_status = 'APPROVED' AND moderator_id IS NOT NULL))
);

CREATE UNIQUE INDEX scam_reports_one_active_per_reporter_entity_idx
    ON scam_reports (reporter_user_id, entity_id)
    WHERE moderation_status IN ('PENDING', 'APPROVED');
CREATE INDEX scam_reports_entity_status_idx ON scam_reports (entity_id, moderation_status);

CREATE TABLE dispute_tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL REFERENCES entities(id) ON DELETE RESTRICT,
    claimant_name TEXT NOT NULL CHECK (length(btrim(claimant_name)) > 0),
    claimant_contact TEXT NOT NULL CHECK (length(btrim(claimant_contact)) > 0),
    rebuttal_chronology TEXT NOT NULL CHECK (length(btrim(rebuttal_chronology)) > 0),
    rebuttal_proof_urls JSONB NOT NULL CHECK (CASE WHEN jsonb_typeof(rebuttal_proof_urls) = 'array' THEN jsonb_array_length(rebuttal_proof_urls) > 0 ELSE FALSE END),
    status TEXT NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'RESOLVED_CLEARED', 'RESOLVED_UPHELD')),
    moderator_id UUID REFERENCES users(id) ON DELETE SET NULL,
    moderator_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX dispute_tickets_entity_status_idx ON dispute_tickets (entity_id, status);

-- Recalculate public aggregates and risk atomically with each report mutation.
CREATE FUNCTION recalculate_entity_risk(target_entity_id UUID) RETURNS VOID
LANGUAGE plpgsql AS $$
DECLARE
    approved_count INTEGER;
    distinct_reporters INTEGER;
    approved_loss BIGINT;
    approved_categories TEXT[];
    latest_report TIMESTAMPTZ;
    trusted BOOLEAN;
    has_open_dispute BOOLEAN;
    has_verified_proof BOOLEAN;
    has_pending_reports BOOLEAN;
    new_risk TEXT;
BEGIN
    SELECT is_trusted INTO trusted FROM entities WHERE id = target_entity_id FOR UPDATE;
    IF NOT FOUND THEN
        RETURN;
    END IF;

    SELECT
        count(*) FILTER (WHERE moderation_status = 'APPROVED'),
        count(DISTINCT reporter_user_id) FILTER (WHERE moderation_status = 'APPROVED'),
        COALESCE(sum(loss_amount) FILTER (WHERE moderation_status = 'APPROVED'), 0),
        COALESCE(array_agg(DISTINCT scam_category) FILTER (WHERE moderation_status = 'APPROVED'), '{}'),
        max(created_at) FILTER (WHERE moderation_status = 'APPROVED'),
        COALESCE(bool_or(evidence_verified) FILTER (WHERE moderation_status = 'APPROVED'), FALSE)
    INTO approved_count, distinct_reporters, approved_loss, approved_categories, latest_report, has_verified_proof
    FROM scam_reports
    WHERE entity_id = target_entity_id;

    SELECT EXISTS (
        SELECT 1 FROM dispute_tickets
        WHERE entity_id = target_entity_id AND status = 'OPEN'
    ) INTO has_open_dispute;
    SELECT EXISTS (
        SELECT 1 FROM scam_reports
        WHERE entity_id = target_entity_id AND moderation_status = 'PENDING'
    ) INTO has_pending_reports;

    IF distinct_reporters >= 2 OR has_verified_proof THEN
        new_risk := 'RED';
    ELSIF trusted AND approved_count = 0 AND NOT has_open_dispute AND NOT has_pending_reports THEN
        new_risk := 'GREEN';
    ELSE
        new_risk := 'YELLOW';
    END IF;

    UPDATE entities
    SET verified_report_count = approved_count,
        total_loss_reported = approved_loss,
        scam_categories = approved_categories,
        last_reported_at = latest_report,
        risk_level = new_risk,
        updated_at = now()
    WHERE id = target_entity_id;
END;
$$;

CREATE FUNCTION recalculate_after_report_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM recalculate_entity_risk(OLD.entity_id);
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.entity_id IS DISTINCT FROM NEW.entity_id THEN
        PERFORM recalculate_entity_risk(OLD.entity_id);
    END IF;
    PERFORM recalculate_entity_risk(NEW.entity_id);
    RETURN NEW;
END;
$$;
CREATE TRIGGER scam_reports_recalculate_risk
AFTER INSERT OR UPDATE OR DELETE ON scam_reports
FOR EACH ROW EXECUTE FUNCTION recalculate_after_report_change();

CREATE FUNCTION recalculate_after_trust_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    PERFORM recalculate_entity_risk(NEW.id);
    RETURN NEW;
END;
$$;
CREATE TRIGGER entities_recalculate_risk_on_trust_change
AFTER UPDATE OF is_trusted ON entities
FOR EACH ROW WHEN (OLD.is_trusted IS DISTINCT FROM NEW.is_trusted)
EXECUTE FUNCTION recalculate_after_trust_change();

CREATE FUNCTION recalculate_after_dispute_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM recalculate_entity_risk(OLD.entity_id);
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.entity_id IS DISTINCT FROM NEW.entity_id THEN
        PERFORM recalculate_entity_risk(OLD.entity_id);
    END IF;
    PERFORM recalculate_entity_risk(NEW.entity_id);
    RETURN NEW;
END;
$$;
CREATE TRIGGER dispute_tickets_recalculate_risk
AFTER INSERT OR UPDATE OR DELETE ON dispute_tickets
FOR EACH ROW EXECUTE FUNCTION recalculate_after_dispute_change();
