package repository

import (
	"context"

	"gamerant/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postLikeRepository struct {
	pool *pgxpool.Pool
}

func NewPostLikeRepository(pool *pgxpool.Pool) domain.PostLikeRepository {
	return &postLikeRepository{pool: pool}
}

func (r *postLikeRepository) Exists(ctx context.Context, postID, userID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM post_likes WHERE post_id = $1 AND user_id = $2)`,
		postID, userID,
	).Scan(&exists)
	return exists, err
}

func (r *postLikeRepository) Create(ctx context.Context, postID, userID int64) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO post_likes (post_id, user_id) VALUES ($1, $2)`, postID, userID)
	return err
}

func (r *postLikeRepository) Delete(ctx context.Context, postID, userID int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2`, postID, userID)
	return err
}
