package store

import (
	"context"
	"fmt"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/lookup"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
	syncapi "github.com/AmirulJusticia0507/cekaman/backend/internal/sync"
	"github.com/jackc/pgx/v5"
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
