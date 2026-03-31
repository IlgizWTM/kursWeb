package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gamerant/backend/internal/domain"
)

type fakePostRepo struct {
	posts    map[int64]*domain.Post
	incCalls int
	decCalls int
}

func (f *fakePostRepo) List(ctx context.Context, userID *int64) ([]*domain.Post, error) {
	out := make([]*domain.Post, 0, len(f.posts))
	for _, p := range f.posts {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakePostRepo) Create(ctx context.Context, post *domain.Post) error {
	if f.posts == nil {
		f.posts = map[int64]*domain.Post{}
	}
	post.ID = int64(len(f.posts) + 1)
	f.posts[post.ID] = &domain.Post{
		ID:        post.ID,
		UserID:    post.UserID,
		GameTitle: post.GameTitle,
		Content:   post.Content,
	}
	return nil
}

func (f *fakePostRepo) GetByID(ctx context.Context, id int64) (*domain.Post, error) {
	p, ok := f.posts[id]
	if !ok {
		return nil, errors.New("no rows")
	}
	cp := *p
	return &cp, nil
}

func (f *fakePostRepo) Update(ctx context.Context, id int64, gameTitle, content string) (*domain.Post, error) {
	p, ok := f.posts[id]
	if !ok {
		return nil, errors.New("no rows")
	}
	p.GameTitle = gameTitle
	p.Content = content
	cp := *p
	return &cp, nil
}

func (f *fakePostRepo) Delete(ctx context.Context, id int64) error {
	delete(f.posts, id)
	return nil
}

func (f *fakePostRepo) IncrementLikes(ctx context.Context, postID int64) error {
	f.incCalls++
	return nil
}

func (f *fakePostRepo) DecrementLikes(ctx context.Context, postID int64) error {
	f.decCalls++
	return nil
}

func likeKey(postID, userID int64) string { return fmt.Sprintf("%d:%d", postID, userID) }

type mutableLikeRepo struct {
	pairs map[string]struct{}
}

func (m *mutableLikeRepo) Exists(ctx context.Context, postID, userID int64) (bool, error) {
	if m.pairs == nil {
		return false, nil
	}
	_, ok := m.pairs[likeKey(postID, userID)]
	return ok, nil
}

func (m *mutableLikeRepo) Create(ctx context.Context, postID, userID int64) error {
	if m.pairs == nil {
		m.pairs = map[string]struct{}{}
	}
	m.pairs[likeKey(postID, userID)] = struct{}{}
	return nil
}

func (m *mutableLikeRepo) Delete(ctx context.Context, postID, userID int64) error {
	delete(m.pairs, likeKey(postID, userID))
	return nil
}

type fakePostLikeRepo struct{}

func (f *fakePostLikeRepo) Exists(ctx context.Context, postID, userID int64) (bool, error) {
	return false, nil
}

func (f *fakePostLikeRepo) Create(ctx context.Context, postID, userID int64) error { return nil }

func (f *fakePostLikeRepo) Delete(ctx context.Context, postID, userID int64) error { return nil }

func TestPostService_Update_OnlyOwner(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "old", Content: "old"},
		},
	}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	_, err := svc.Update(context.Background(), 1, 99, "new", "new")
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestPostService_Update_OwnerSuccess(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "old", Content: "old"},
		},
	}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	updated, err := svc.Update(context.Background(), 1, 10, "new title", "new content")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if updated.GameTitle != "new title" || updated.Content != "new content" {
		t.Fatalf("unexpected updated post: %+v", updated)
	}
}

func TestPostService_Delete_OnlyOwner(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "old", Content: "old"},
		},
	}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	err := svc.Delete(context.Background(), 1, 99)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestPostService_Delete_OwnerSuccess(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "old", Content: "old"},
		},
	}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	if err := svc.Delete(context.Background(), 1, 10); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected post to be deleted")
	}
}

func TestPostService_Update_NotFound(t *testing.T) {
	repo := &fakePostRepo{posts: map[int64]*domain.Post{}}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	_, err := svc.Update(context.Background(), 99, 10, "t", "c")
	if !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}
}

func TestPostService_Update_EmptyFields(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "old", Content: "old"},
		},
	}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	_, err := svc.Update(context.Background(), 1, 10, "", "content")
	if err == nil || err.Error() != "gameTitle and content required" {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestPostService_Delete_NotFound(t *testing.T) {
	repo := &fakePostRepo{posts: map[int64]*domain.Post{}}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	err := svc.Delete(context.Background(), 99, 10)
	if !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected ErrPostNotFound, got %v", err)
	}
}

func TestPostService_Create_Success(t *testing.T) {
	repo := &fakePostRepo{}
	svc := NewPostService(repo, &fakePostLikeRepo{})

	p, err := svc.Create(context.Background(), 5, "Game", "Body")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if p.UserID != 5 || p.GameTitle != "Game" || p.Content != "Body" || p.ID == 0 {
		t.Fatalf("unexpected post: %+v", p)
	}
}

func TestPostService_Like_FirstThenIdempotent(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "g", Content: "c"},
		},
	}
	likes := &mutableLikeRepo{}
	svc := NewPostService(repo, likes)

	if err := svc.Like(context.Background(), 1, 20); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if repo.incCalls != 1 {
		t.Fatalf("expected one increment, got %d", repo.incCalls)
	}
	if err := svc.Like(context.Background(), 1, 20); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if repo.incCalls != 1 {
		t.Fatalf("idempotent like should not increment again, got %d", repo.incCalls)
	}
}

func TestPostService_Unlike_WhenPresentThenIdempotent(t *testing.T) {
	repo := &fakePostRepo{
		posts: map[int64]*domain.Post{
			1: {ID: 1, UserID: 10, GameTitle: "g", Content: "c"},
		},
	}
	likes := &mutableLikeRepo{}
	svc := NewPostService(repo, likes)

	_ = svc.Like(context.Background(), 1, 20)
	if err := svc.Unlike(context.Background(), 1, 20); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if repo.decCalls != 1 {
		t.Fatalf("expected one decrement, got %d", repo.decCalls)
	}
	if err := svc.Unlike(context.Background(), 1, 20); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if repo.decCalls != 1 {
		t.Fatalf("idempotent unlike should not decrement again, got %d", repo.decCalls)
	}
}

