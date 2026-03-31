package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gamerant/backend/internal/config"
	"gamerant/backend/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepo struct {
	usersByID    map[int64]*domain.User
	usersByEmail map[string]*domain.User
}

func (f *fakeUserRepo) Create(ctx context.Context, user *domain.User) error {
	if f.usersByID == nil {
		f.usersByID = map[int64]*domain.User{}
		f.usersByEmail = map[string]*domain.User{}
	}
	user.ID = int64(len(f.usersByID) + 1)
	user.CreatedAt = time.Now()
	f.usersByID[user.ID] = &domain.User{ID: user.ID, Email: user.Email, PasswordHash: user.PasswordHash, CreatedAt: user.CreatedAt}
	f.usersByEmail[user.Email] = f.usersByID[user.ID]
	return nil
}

func (f *fakeUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u, ok := f.usersByEmail[email]
	if !ok {
		return nil, errors.New("no rows")
	}
	cp := *u
	return &cp, nil
}

func (f *fakeUserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	u, ok := f.usersByID[id]
	if !ok {
		return nil, errors.New("no rows")
	}
	cp := *u
	return &cp, nil
}

func (f *fakeUserRepo) UpdateEmail(ctx context.Context, id int64, email string) (*domain.User, error) {
	u, ok := f.usersByID[id]
	if !ok {
		return nil, errors.New("no rows")
	}
	delete(f.usersByEmail, u.Email)
	u.Email = email
	f.usersByEmail[email] = u
	cp := *u
	return &cp, nil
}

func (f *fakeUserRepo) UpdatePasswordHash(ctx context.Context, id int64, passwordHash string) error {
	u, ok := f.usersByID[id]
	if !ok {
		return errors.New("no rows")
	}
	u.PasswordHash = passwordHash
	return nil
}

func (f *fakeUserRepo) Delete(ctx context.Context, id int64) error {
	u, ok := f.usersByID[id]
	if !ok {
		return errors.New("no rows")
	}
	delete(f.usersByEmail, u.Email)
	delete(f.usersByID, id)
	return nil
}

type fakeTokenRepo struct {
	deletedUserIDs []int64
	deletedHashes  []string
	byHash         map[string]*domain.RefreshToken
}

func (f *fakeTokenRepo) Create(ctx context.Context, token *domain.RefreshToken) error {
	if f.byHash == nil {
		f.byHash = map[string]*domain.RefreshToken{}
	}
	cp := *token
	f.byHash[token.TokenHash] = &cp
	return nil
}

func (f *fakeTokenRepo) GetByTokenHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	if f.byHash == nil {
		return nil, errors.New("no rows")
	}
	t, ok := f.byHash[hash]
	if !ok {
		return nil, errors.New("no rows")
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTokenRepo) DeleteByTokenHash(ctx context.Context, hash string) error {
	f.deletedHashes = append(f.deletedHashes, hash)
	if f.byHash != nil {
		delete(f.byHash, hash)
	}
	return nil
}

func (f *fakeTokenRepo) DeleteByUserID(ctx context.Context, userID int64) error {
	f.deletedUserIDs = append(f.deletedUserIDs, userID)
	return nil
}

func (f *fakeTokenRepo) DeleteExpired(ctx context.Context) error { return nil }

func TestAuthService_UpdateMe_EmailConflict(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "12345678901234567890123456789012",
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
	}
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "a@example.com", PasswordHash: "x"},
			2: {ID: 2, Email: "b@example.com", PasswordHash: "y"},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["a@example.com"] = users.usersByID[1]
	users.usersByEmail["b@example.com"] = users.usersByID[2]
	tokens := &fakeTokenRepo{}

	svc := NewAuthService(cfg, users, tokens)

	email := "b@example.com"
	_, err := svc.UpdateMe(context.Background(), 1, &email, nil)
	if !errors.Is(err, domain.ErrUserExists) {
		t.Fatalf("expected ErrUserExists, got %v", err)
	}
}

func TestAuthService_DeleteMe_DeletesTokensAndUser(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "12345678901234567890123456789012",
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
	}
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "a@example.com", PasswordHash: "x"},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["a@example.com"] = users.usersByID[1]
	tokens := &fakeTokenRepo{}

	svc := NewAuthService(cfg, users, tokens)

	if err := svc.DeleteMe(context.Background(), 1); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(tokens.deletedUserIDs) != 1 || tokens.deletedUserIDs[0] != 1 {
		t.Fatalf("expected tokens deleted for user 1, got %#v", tokens.deletedUserIDs)
	}
	if _, err := users.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected user to be deleted")
	}
}

func testAuthConfig() *config.Config {
	return &config.Config{
		JWTSecret:     "12345678901234567890123456789012",
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
	}
}

func TestAuthService_Register_UserExists(t *testing.T) {
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "taken@example.com", PasswordHash: "x"},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["taken@example.com"] = users.usersByID[1]
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	err := svc.Register(context.Background(), "taken@example.com", "password123")
	if !errors.Is(err, domain.ErrUserExists) {
		t.Fatalf("expected ErrUserExists, got %v", err)
	}
}

func TestAuthService_Register_Success(t *testing.T) {
	users := &fakeUserRepo{}
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	if err := svc.Register(context.Background(), "new@example.com", "password123"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	u, err := users.GetByEmail(context.Background(), "new@example.com")
	if err != nil || u == nil || u.Email != "new@example.com" {
		t.Fatalf("expected created user, got u=%v err=%v", u, err)
	}
}

func TestAuthService_Login_UnknownUser(t *testing.T) {
	users := &fakeUserRepo{}
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	_, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	if !errors.Is(err, domain.ErrInvalidCreds) {
		t.Fatalf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "u@example.com", PasswordHash: string(hash)},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["u@example.com"] = users.usersByID[1]
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	_, err = svc.Login(context.Background(), "u@example.com", "wrong")
	if !errors.Is(err, domain.ErrInvalidCreds) {
		t.Fatalf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "ok@example.com", PasswordHash: string(hash)},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["ok@example.com"] = users.usersByID[1]
	tokens := &fakeTokenRepo{}

	toks, err := NewAuthService(testAuthConfig(), users, tokens).Login(context.Background(), "ok@example.com", "secret123")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if toks.AccessToken == "" || toks.RefreshToken == "" || toks.User == nil || toks.User.ID != 1 {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
}

func TestAuthService_Refresh_EmptyToken(t *testing.T) {
	svc := NewAuthService(testAuthConfig(), &fakeUserRepo{}, &fakeTokenRepo{})

	_, err := svc.Refresh(context.Background(), "")
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestAuthService_Refresh_UnknownToken(t *testing.T) {
	svc := NewAuthService(testAuthConfig(), &fakeUserRepo{}, &fakeTokenRepo{})

	_, err := svc.Refresh(context.Background(), "not-in-store")
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestAuthService_Refresh_Success(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("x"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "r@example.com", PasswordHash: string(hash)},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["r@example.com"] = users.usersByID[1]

	raw := "refresh-token-value"
	th := hashToken(raw)
	tokens := &fakeTokenRepo{
		byHash: map[string]*domain.RefreshToken{
			th: {UserID: 1, TokenHash: th, ExpiresAt: time.Now().Add(time.Hour)},
		},
	}

	toks, err := NewAuthService(testAuthConfig(), users, tokens).Refresh(context.Background(), raw)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if toks.AccessToken == "" || toks.RefreshToken == "" || toks.User == nil || toks.User.ID != 1 {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
	if len(tokens.deletedHashes) != 1 || tokens.deletedHashes[0] != th {
		t.Fatalf("expected old refresh hash deleted, got %#v", tokens.deletedHashes)
	}
}

func TestAuthService_Logout_EmptyToken(t *testing.T) {
	svc := NewAuthService(testAuthConfig(), &fakeUserRepo{}, &fakeTokenRepo{})

	if err := svc.Logout(context.Background(), ""); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestAuthService_UpdateMe_NoChanges(t *testing.T) {
	svc := NewAuthService(testAuthConfig(), &fakeUserRepo{}, &fakeTokenRepo{})

	_, err := svc.UpdateMe(context.Background(), 1, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no changes") {
		t.Fatalf("expected no changes error, got %v", err)
	}
}

func TestAuthService_UpdateMe_UserNotFound(t *testing.T) {
	svc := NewAuthService(testAuthConfig(), &fakeUserRepo{}, &fakeTokenRepo{})

	email := "x@example.com"
	_, err := svc.UpdateMe(context.Background(), 99, &email, nil)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestAuthService_UpdateMe_EmptyEmail(t *testing.T) {
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "a@example.com", PasswordHash: "x"},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["a@example.com"] = users.usersByID[1]
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	empty := ""
	_, err := svc.UpdateMe(context.Background(), 1, &empty, nil)
	if err == nil || !strings.Contains(err.Error(), "email required") {
		t.Fatalf("expected email required error, got %v", err)
	}
}

func TestAuthService_UpdateMe_ShortPassword(t *testing.T) {
	users := &fakeUserRepo{
		usersByID: map[int64]*domain.User{
			1: {ID: 1, Email: "a@example.com", PasswordHash: "x"},
		},
		usersByEmail: map[string]*domain.User{},
	}
	users.usersByEmail["a@example.com"] = users.usersByID[1]
	svc := NewAuthService(testAuthConfig(), users, &fakeTokenRepo{})

	short := "12345"
	_, err := svc.UpdateMe(context.Background(), 1, nil, &short)
	if err == nil || !strings.Contains(err.Error(), "6 characters") {
		t.Fatalf("expected password length error, got %v", err)
	}
}

