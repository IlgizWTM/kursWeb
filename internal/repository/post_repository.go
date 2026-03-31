package repository

import (
	"context"

	"gamerant/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postRepository struct {
	pool *pgxpool.Pool
}

func NewPostRepository(pool *pgxpool.Pool) domain.PostRepository {
	return &postRepository{pool: pool}
}

func (r *postRepository) List(ctx context.Context, userID *int64) ([]*domain.Post, error) {
	uid := int64(0)
	if userID != nil {
		uid = *userID
	}

	rows, err := r.pool.Query(ctx,
		`SELECT p.id, p.user_id, p.game_title, p.content, p.likes_count, p.created_at,
		        EXISTS(SELECT 1 FROM post_likes pl WHERE pl.post_id = p.id AND pl.user_id = $1) as liked_by_user
		 FROM posts p ORDER BY p.created_at DESC`,
		uid,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.GameTitle, &p.Content, &p.LikesCount, &p.CreatedAt, &p.LikedByUser); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, rows.Err()
}

func (r *postRepository) Create(ctx context.Context, post *domain.Post) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO posts (user_id, game_title, content, likes_count) VALUES ($1, $2, $3, 0) RETURNING id, created_at`,
		post.UserID, post.GameTitle, post.Content,
	).Scan(&post.ID, &post.CreatedAt)
}

func (r *postRepository) GetByID(ctx context.Context, id int64) (*domain.Post, error) {
	var p domain.Post
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, game_title, content, likes_count, created_at FROM posts WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.UserID, &p.GameTitle, &p.Content, &p.LikesCount, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) Update(ctx context.Context, id int64, gameTitle, content string) (*domain.Post, error) {
	var p domain.Post
	err := r.pool.QueryRow(ctx,
		`UPDATE posts SET game_title = $2, content = $3 WHERE id = $1
		 RETURNING id, user_id, game_title, content, likes_count, created_at`,
		id, gameTitle, content,
	).Scan(&p.ID, &p.UserID, &p.GameTitle, &p.Content, &p.LikesCount, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM posts WHERE id = $1`, id)
	return err
}

func (r *postRepository) IncrementLikes(ctx context.Context, postID int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE posts SET likes_count = likes_count + 1 WHERE id = $1`, postID)
	return err
}

func (r *postRepository) DecrementLikes(ctx context.Context, postID int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE posts SET likes_count = GREATEST(0, likes_count - 1) WHERE id = $1`, postID)
	return err
}
