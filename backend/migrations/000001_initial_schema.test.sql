BEGIN;
DO $$
DECLARE
    reporter_one UUID := gen_random_uuid();
    reporter_two UUID := gen_random_uuid();
    moderator UUID := gen_random_uuid();
    target UUID := gen_random_uuid();
    first_report UUID;
    second_report UUID;
    actual_risk TEXT;
    actual_count INTEGER;
    actual_loss BIGINT;
BEGIN
    INSERT INTO users (id) VALUES (reporter_one), (reporter_two), (moderator);
    INSERT INTO entities (id, entity_type, normalized_value) VALUES (target, 'BANK_ACCOUNT', 'test-entity-' || target::text);
    SELECT risk_level INTO actual_risk FROM entities WHERE id = target;
    IF actual_risk <> 'YELLOW' THEN RAISE EXCEPTION 'new entities must be YELLOW, got %', actual_risk; END IF;

    UPDATE entities SET is_trusted = TRUE WHERE id = target;
    SELECT risk_level INTO actual_risk FROM entities WHERE id = target;
    IF actual_risk <> 'GREEN' THEN RAISE EXCEPTION 'trusted entity should be GREEN, got %', actual_risk; END IF;

    INSERT INTO dispute_tickets (entity_id, claimant_name, claimant_contact, rebuttal_chronology, rebuttal_proof_urls)
    VALUES (target, 'Test claimant', 'test@example.invalid', 'Test dispute', '[{"object":"private-test-proof"}]');
    SELECT risk_level INTO actual_risk FROM entities WHERE id = target;
    IF actual_risk <> 'YELLOW' THEN RAISE EXCEPTION 'open dispute should suspend GREEN, got %', actual_risk; END IF;
    UPDATE dispute_tickets SET status = 'RESOLVED_CLEARED' WHERE entity_id = target;

    INSERT INTO scam_reports (entity_id, reporter_user_id, scam_category, chronology, evidence_urls, loss_amount)
    VALUES (target, reporter_one, 'TEST', 'Pending report', '[{"object":"private-test-evidence"}]', 25000)
    RETURNING id INTO first_report;
    SELECT risk_level, verified_report_count INTO actual_risk, actual_count FROM entities WHERE id = target;
    IF actual_risk <> 'YELLOW' OR actual_count <> 0 THEN RAISE EXCEPTION 'pending report affected risk/count: %, %', actual_risk, actual_count; END IF;

    UPDATE scam_reports SET moderation_status = 'APPROVED', moderator_id = moderator WHERE id = first_report;
    SELECT risk_level, verified_report_count INTO actual_risk, actual_count FROM entities WHERE id = target;
    IF actual_risk <> 'YELLOW' OR actual_count <> 1 THEN RAISE EXCEPTION 'single unverified approved report state unexpected: %, %', actual_risk, actual_count; END IF;

    INSERT INTO scam_reports (entity_id, reporter_user_id, scam_category, chronology, evidence_urls, loss_amount, moderation_status, moderator_id)
    VALUES (target, reporter_two, 'TEST', 'Second approved report', '[{"object":"private-test-evidence-2"}]', 40000, 'APPROVED', moderator)
    RETURNING id INTO second_report;
    SELECT risk_level, verified_report_count, total_loss_reported INTO actual_risk, actual_count, actual_loss FROM entities WHERE id = target;
    IF actual_risk <> 'RED' OR actual_count <> 2 OR actual_loss <> 65000 THEN RAISE EXCEPTION 'two reporters should produce RED and correct aggregates: %, %, %', actual_risk, actual_count, actual_loss; END IF;

    UPDATE scam_reports SET moderation_status = 'REJECTED' WHERE id = second_report;
    UPDATE scam_reports SET evidence_verified = TRUE WHERE id = first_report;
    SELECT risk_level INTO actual_risk FROM entities WHERE id = target;
    IF actual_risk <> 'RED' THEN RAISE EXCEPTION 'one moderator-verified report should produce RED, got %', actual_risk; END IF;
END;
$$;
ROLLBACK;
