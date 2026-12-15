-- Rollback for 000001_initial_schema.up.sql. The shared pg_trgm extension is retained.
DROP TRIGGER IF EXISTS dispute_tickets_recalculate_risk ON dispute_tickets;
DROP TRIGGER IF EXISTS entities_recalculate_risk_on_trust_change ON entities;
DROP TRIGGER IF EXISTS scam_reports_recalculate_risk ON scam_reports;
DROP FUNCTION IF EXISTS recalculate_after_dispute_change();
DROP FUNCTION IF EXISTS recalculate_after_trust_change();
DROP FUNCTION IF EXISTS recalculate_after_report_change();
DROP FUNCTION IF EXISTS recalculate_entity_risk(UUID);
DROP TABLE IF EXISTS dispute_tickets;
DROP TABLE IF EXISTS scam_reports;
DROP TABLE IF EXISTS entities;
DROP TABLE IF EXISTS users;
