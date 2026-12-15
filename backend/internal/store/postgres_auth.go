package store

import (
	"context"
	"fmt"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GoogleUsers struct{ pool *pgxpool.Pool }

func NewGoogleUsers(pool *pgxpool.Pool) *GoogleUsers { return &GoogleUsers{pool: pool} }

func (s *GoogleUsers) UpsertGoogle(ctx context.Context, subject string) (auth.User, error) {
	var user auth.User
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (google_sub)
		VALUES ($1)
		ON CONFLICT (google_sub) DO UPDATE SET updated_at = now()
		RETURNING id::text, role, is_banned
	`, subject).Scan(&user.ID, &user.Role, &user.Banned)
	if err != nil {
		return auth.User{}, fmt.Errorf("upsert Google user: %w", err)
	}
	return user, nil
}

func (s *GoogleUsers) GetUser(ctx context.Context, id string) (auth.User, error) {
	var user auth.User
	err := s.pool.QueryRow(ctx, `SELECT id::text, role, is_banned FROM users WHERE id = $1`, id).Scan(&user.ID, &user.Role, &user.Banned)
	if err != nil {
		if err == pgx.ErrNoRows {
			return auth.User{}, auth.ErrNotAuthenticated
		}
		return auth.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}
