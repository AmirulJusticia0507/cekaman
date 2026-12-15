package store

import (
	"context"
	"fmt"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/lookup"
	"github.com/AmirulJusticia0507/cekaman/backend/internal/normalizer"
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
