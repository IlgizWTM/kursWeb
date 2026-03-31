package domain

import (
	"context"
	"errors"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrInvalidCreds = errors.New("invalid email or password")
	ErrInvalidToken = errors.New("invalid refresh token")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
)


type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	UpdateEmail(ctx context.Context, id int64, email string) (*User, error)
	UpdatePasswordHash(ctx context.Context, id int64, passwordHash string) error
	Delete(ctx context.Context, id int64) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	GetByTokenHash(ctx context.Context, hash string) (*RefreshToken, error)
	DeleteByTokenHash(ctx context.Context, hash string) error
	DeleteByUserID(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context) error
}

type PostRepository interface {
	List(ctx context.Context, userID *int64) ([]*Post, error)
	Create(ctx context.Context, post *Post) error
	GetByID(ctx context.Context, id int64) (*Post, error)
	Update(ctx context.Context, id int64, gameTitle, content string) (*Post, error)
	Delete(ctx context.Context, id int64) error
	IncrementLikes(ctx context.Context, postID int64) error
	DecrementLikes(ctx context.Context, postID int64) error
}

type PostLikeRepository interface {
	Exists(ctx context.Context, postID, userID int64) (bool, error)
	Create(ctx context.Context, postID, userID int64) error
	Delete(ctx context.Context, postID, userID int64) error
}

type AuthService interface {
	Register(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (*Tokens, error)
	Refresh(ctx context.Context, refreshToken string) (*Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
	UpdateMe(ctx context.Context, userID int64, email *string, password *string) (*User, error)
	DeleteMe(ctx context.Context, userID int64) error
}

type PostService interface {
	List(ctx context.Context, userID *int64) ([]*Post, error)
	Create(ctx context.Context, userID int64, gameTitle, content string) (*Post, error)
	Update(ctx context.Context, postID, userID int64, gameTitle, content string) (*Post, error)
	Delete(ctx context.Context, postID, userID int64) error
	Like(ctx context.Context, postID, userID int64) error
	Unlike(ctx context.Context, postID, userID int64) error
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
	User         *User
}
