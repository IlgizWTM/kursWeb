package service

import (
	"context"
	"errors"
	"fmt"

	"gamerant/backend/internal/domain"
)

var ErrPostNotFound = errors.New("post not found")

type postService struct {
	postRepo     domain.PostRepository
	postLikeRepo domain.PostLikeRepository
}

func NewPostService(postRepo domain.PostRepository, postLikeRepo domain.PostLikeRepository) domain.PostService {
	return &postService{
		postRepo:     postRepo,
		postLikeRepo: postLikeRepo,
	}
}

func (s *postService) List(ctx context.Context, userID *int64) ([]*domain.Post, error) {
	return s.postRepo.List(ctx, userID)
}

func (s *postService) Create(ctx context.Context, userID int64, gameTitle, content string) (*domain.Post, error) {
	post := &domain.Post{
		UserID:    userID,
		GameTitle: gameTitle,
		Content:   content,
	}
	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *postService) Update(ctx context.Context, postID, userID int64, gameTitle, content string) (*domain.Post, error) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, ErrPostNotFound
	}
	if post.UserID != userID {
		return nil, domain.ErrForbidden
	}
	if gameTitle == "" || content == "" {
		return nil, fmt.Errorf("gameTitle and content required")
	}
	return s.postRepo.Update(ctx, postID, gameTitle, content)
}

func (s *postService) Delete(ctx context.Context, postID, userID int64) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return ErrPostNotFound
	}
	if post.UserID != userID {
		return domain.ErrForbidden
	}
	return s.postRepo.Delete(ctx, postID)
}

func (s *postService) Like(ctx context.Context, postID, userID int64) error {
	exists, err := s.postLikeRepo.Exists(ctx, postID, userID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if err := s.postLikeRepo.Create(ctx, postID, userID); err != nil {
		return err
	}
	return s.postRepo.IncrementLikes(ctx, postID)
}

func (s *postService) Unlike(ctx context.Context, postID, userID int64) error {
	exists, err := s.postLikeRepo.Exists(ctx, postID, userID)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if err := s.postLikeRepo.Delete(ctx, postID, userID); err != nil {
		return err
	}
	return s.postRepo.DecrementLikes(ctx, postID)
}
