package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Avikshit28/DevRoom/internal/db"
)

func (h *Handler) findOrCreateUser(ctx context.Context, provider string, p Profile) (db.User, error) {
	// a. Returning user: this GitHub/Google account is already linked.
	row, err := h.queries.GetUserByIdentity(ctx, db.GetUserByIdentityParams{
		Provider:       provider,
		ProviderUserID: p.ProviderUserID,
	})
	if err == nil {
		return db.User{
			ID:        row.ID,
			Email:     row.Email,
			Name:      row.Name,
			AvatarUrl: row.AvatarUrl,
			CreatedAt: row.CreatedAt,
		}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, fmt.Errorf("get user by identity: %w", err)
	}

	// b/c. New identity: link to an existing user by verified email, or create one.
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return db.User{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing if Commit succeeds

	q := h.queries.WithTx(tx)

	user, err := q.UpsertUserByEmail(ctx, db.UpsertUserByEmailParams{
		Email:     p.Email,
		Name:      p.Name,
		AvatarUrl: p.AvatarUrl,
	})
	if err != nil {
		return db.User{}, fmt.Errorf("find or create user by email: %w", err)
	}

	err = q.CreateIdentity(ctx, db.CreateIdentityParams{
		UserID:         user.ID,
		Provider:       provider,
		ProviderUserID: p.ProviderUserID,
		Email:          p.Email,
	})
	if err != nil {
		return db.User{}, fmt.Errorf("create identity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return db.User{}, fmt.Errorf("commit tx: %w", err)
	}
	return user, nil
}
