package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/dispute"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/lookup"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/moderation"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/report"
	syncapi "github.com/AmirulJusticia0507/cekaman/backend/internal/sync"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(pool *pgxpool.Pool) *Postgres { return &Postgres{pool: pool} }

func (s *Postgres) Lookup(ctx context.Context, entity normalizer.Entity) (lookup.Record, bool, error) {
	var result lookup.Record
	var lastReportedAt pgtype.Timestamptz
	err := s.pool.QueryRow(ctx, `
		SELECT risk_level, verified_report_count, total_loss_reported, scam_categories, last_reported_at
		FROM entities
		WHERE entity_type = $1 AND normalized_value = $2 AND provider_code IS NOT DISTINCT FROM $3
	`, string(entity.Type), entity.NormalizedValue, nullableProvider(entity.ProviderCode)).Scan(
		&result.RiskLevel, &result.VerifiedReportCount, &result.TotalLossReported, &result.ScamCategories, &lastReportedAt,
	)
	if err == pgx.ErrNoRows {
		return lookup.Record{}, false, nil
	}
	if err != nil {
		return lookup.Record{}, false, fmt.Errorf("lookup entity: %w", err)
	}
	if lastReportedAt.Valid {
		result.LastReportedAt = lastReportedAt.Time
		result.HasLastReportedAt = true
	}
	return result, true, nil
}

func nullableProvider(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (s *Postgres) ListHighRisk(ctx context.Context, since *time.Time) ([]syncapi.Record, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if since == nil {
		rows, err = s.pool.Query(ctx, `
			SELECT entity_type, normalized_value, COALESCE(provider_code, ''), risk_level,
			       verified_report_count, total_loss_reported, scam_categories, last_reported_at, updated_at
			FROM entities
			WHERE risk_level = 'RED'
			ORDER BY updated_at ASC, id ASC
			LIMIT 10000
		`)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT entity_type, normalized_value, COALESCE(provider_code, ''), risk_level,
			       verified_report_count, total_loss_reported, scam_categories, last_reported_at, updated_at
			FROM entities
			WHERE updated_at > $1
			ORDER BY updated_at ASC, id ASC
			LIMIT 10000
		`, *since)
	}
	if err != nil {
		return nil, fmt.Errorf("list high-risk entities: %w", err)
	}
	defer rows.Close()

	items := []syncapi.Record{}
	for rows.Next() {
		var (
			item           syncapi.Record
			entityType     string
			lastReportedAt pgtype.Timestamptz
		)
		if err := rows.Scan(
			&entityType, &item.NormalizedValue, &item.ProviderCode, &item.RiskLevel,
			&item.VerifiedReportCount, &item.TotalLossReported, &item.ScamCategories, &lastReportedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan high-risk entity: %w", err)
		}
		item.EntityType = normalizer.EntityType(entityType)
		if lastReportedAt.Valid {
			t := lastReportedAt.Time.UTC()
			item.LastReportedAt = &t
		}
		item.UpdatedAt = item.UpdatedAt.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate high-risk entities: %w", err)
	}
	return items, nil
}

func (s *Postgres) CreateDispute(ctx context.Context, input dispute.CreateInput) (dispute.CreatedTicket, error) {
	proofJSON, err := json.Marshal(input.RebuttalProofURLs)
	if err != nil {
		return dispute.CreatedTicket{}, fmt.Errorf("marshal proof urls: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return dispute.CreatedTicket{}, fmt.Errorf("begin dispute transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var entityID string
	err = tx.QueryRow(ctx, `
		INSERT INTO entities (entity_type, normalized_value, provider_code)
		VALUES ($1, $2, $3)
		ON CONFLICT (entity_type, provider_code, normalized_value)
		DO UPDATE SET updated_at = entities.updated_at
		RETURNING id::text
	`, string(input.Entity.Type), input.Entity.NormalizedValue, nullableProvider(input.Entity.ProviderCode)).Scan(&entityID)
	if err != nil {
		return dispute.CreatedTicket{}, fmt.Errorf("upsert disputed entity: %w", err)
	}

	var ticket dispute.CreatedTicket
	err = tx.QueryRow(ctx, `
		INSERT INTO dispute_tickets (
			entity_id, claimant_name, claimant_contact, rebuttal_chronology, rebuttal_proof_urls
		)
		VALUES ($1::uuid, $2, $3, $4, $5::jsonb)
		RETURNING id::text, status, created_at
	`, entityID, input.ClaimantName, input.ClaimantContact, input.RebuttalChronology, string(proofJSON)).Scan(
		&ticket.TicketID, &ticket.Status, &ticket.CreatedAt,
	)
	if err != nil {
		return dispute.CreatedTicket{}, fmt.Errorf("insert dispute ticket: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return dispute.CreatedTicket{}, fmt.Errorf("commit dispute transaction: %w", err)
	}

	ticket.EntityType = input.Entity.Type
	ticket.NormalizedValue = input.Entity.NormalizedValue
	ticket.ProviderCode = input.Entity.ProviderCode
	ticket.CreatedAt = ticket.CreatedAt.UTC()
	return ticket, nil
}

func (s *Postgres) CreateReport(ctx context.Context, input report.CreateInput) (report.CreatedReport, error) {
	evidenceJSON, err := json.Marshal(input.EvidenceURLs)
	if err != nil {
		return report.CreatedReport{}, fmt.Errorf("marshal evidence urls: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return report.CreatedReport{}, fmt.Errorf("begin report transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var entityID string
	err = tx.QueryRow(ctx, `
		INSERT INTO entities (entity_type, normalized_value, provider_code)
		VALUES ($1, $2, $3)
		ON CONFLICT (entity_type, provider_code, normalized_value)
		DO UPDATE SET updated_at = entities.updated_at
		RETURNING id::text
	`, string(input.Entity.Type), input.Entity.NormalizedValue, nullableProvider(input.Entity.ProviderCode)).Scan(&entityID)
	if err != nil {
		return report.CreatedReport{}, fmt.Errorf("upsert reported entity: %w", err)
	}

	var incidentDate any
	if input.IncidentDate != nil {
		incidentDate = *input.IncidentDate
	}

	var created report.CreatedReport
	err = tx.QueryRow(ctx, `
		INSERT INTO scam_reports (
			entity_id, reporter_user_id, incident_date, loss_amount,
			scam_category, chronology, evidence_urls, moderation_status, evidence_verified
		)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7::jsonb, 'PENDING', FALSE)
		RETURNING id::text, moderation_status, created_at
	`, entityID, input.ReporterUserID, incidentDate, input.LossAmount, input.ScamCategory, input.Chronology, string(evidenceJSON)).Scan(
		&created.ReportID, &created.ModerationStatus, &created.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return report.CreatedReport{}, report.ErrDuplicateActiveReport
		}
		return report.CreatedReport{}, fmt.Errorf("insert scam report: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return report.CreatedReport{}, fmt.Errorf("commit report transaction: %w", err)
	}

	created.EntityType = input.Entity.Type
	created.NormalizedValue = input.Entity.NormalizedValue
	created.ProviderCode = input.Entity.ProviderCode
	created.CreatedAt = created.CreatedAt.UTC()
	return created, nil
}

func (s *Postgres) ListReportsForModeration(ctx context.Context, status string) ([]moderation.QueueItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id::text, e.id::text, e.entity_type, e.normalized_value, COALESCE(e.provider_code, ''),
		       e.risk_level, r.incident_date, r.loss_amount, r.scam_category, r.chronology,
		       jsonb_array_length(r.evidence_urls), r.moderation_status, r.evidence_verified,
		       COALESCE(r.moderator_note, ''), r.created_at
		FROM scam_reports r
		JOIN entities e ON e.id = r.entity_id
		WHERE r.moderation_status = $1
		ORDER BY r.created_at ASC
		LIMIT 100
	`, status)
	if err != nil {
		return nil, fmt.Errorf("list moderation reports: %w", err)
	}
	defer rows.Close()

	items := []moderation.QueueItem{}
	for rows.Next() {
		var (
			item         moderation.QueueItem
			entityType   string
			incidentDate pgtype.Date
		)
		if err := rows.Scan(
			&item.ReportID, &item.EntityID, &entityType, &item.NormalizedValue, &item.ProviderCode,
			&item.CurrentRiskLevel, &incidentDate, &item.LossAmount, &item.ScamCategory, &item.Chronology,
			&item.EvidenceCount, &item.ModerationStatus, &item.EvidenceVerified, &item.ModeratorNote, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan moderation report: %w", err)
		}
		item.EntityType = normalizer.EntityType(entityType)
		if incidentDate.Valid {
			formatted := incidentDate.Time.Format("2006-01-02")
			item.IncidentDate = &formatted
		}
		item.CreatedAt = item.CreatedAt.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate moderation reports: %w", err)
	}
	return items, nil
}

func (s *Postgres) ModerateReport(ctx context.Context, input moderation.DecisionInput) (moderation.DecisionResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return moderation.DecisionResult{}, fmt.Errorf("begin moderation transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var result moderation.DecisionResult
	err = tx.QueryRow(ctx, `
		UPDATE scam_reports
		SET moderation_status = $1,
		    evidence_verified = $2,
		    moderator_id = $3::uuid,
		    moderator_note = NULLIF($4, ''),
		    updated_at = now()
		WHERE id = $5::uuid
		RETURNING id::text, entity_id::text, moderation_status, evidence_verified
	`, input.Status, input.EvidenceVerified, input.ModeratorID, input.ModeratorNote, input.ReportID).Scan(
		&result.ReportID, &result.EntityID, &result.ModerationStatus, &result.EvidenceVerified,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return moderation.DecisionResult{}, moderation.ErrReportNotFound
	}
	if err != nil {
		return moderation.DecisionResult{}, fmt.Errorf("update report moderation: %w", err)
	}

	if _, err := tx.Exec(ctx, `SELECT recalculate_entity_risk($1::uuid)`, result.EntityID); err != nil {
		return moderation.DecisionResult{}, fmt.Errorf("recalculate entity risk: %w", err)
	}

	err = tx.QueryRow(ctx, `
		SELECT risk_level, verified_report_count, total_loss_reported
		FROM entities
		WHERE id = $1::uuid
	`, result.EntityID).Scan(&result.EntityRiskLevel, &result.VerifiedReportCount, &result.TotalLossReported)
	if err != nil {
		return moderation.DecisionResult{}, fmt.Errorf("read recalculated entity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return moderation.DecisionResult{}, fmt.Errorf("commit moderation transaction: %w", err)
	}
	return result, nil
}
