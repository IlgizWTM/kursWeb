package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"gamerant/backend/internal/config"
	"gamerant/backend/internal/domain"
	"gamerant/backend/internal/middleware"
)

const (
	cookieAccess  = "access_token"
	cookieRefresh = "refresh_token"
	cookiePath    = "/"
)

type AuthHandler struct {
	cfg        *config.Config
	authSvc    domain.AuthService
}

func NewAuthHandler(cfg *config.Config, authSvc domain.AuthService) *AuthHandler {
	return &AuthHandler{cfg: cfg, authSvc: authSvc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		Error(w, http.StatusBadRequest, "email and password required")
		return
	}
	if len(req.Password) < 6 {
		Error(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	err := h.authSvc.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		if err == domain.ErrUserExists {
			Error(w, http.StatusConflict, "user already exists")
			return
		}
		Error(w, http.StatusInternalServerError, "registration failed")
		return
	}

	JSON(w, http.StatusCreated, map[string]string{"message": "registered successfully"})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		Error(w, http.StatusBadRequest, "email and password required")
		return
	}

	tokens, err := h.authSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if err == domain.ErrInvalidCreds {
			Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	h.setAuthCookies(w, tokens)
	JSON(w, http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":    tokens.User.ID,
			"email": tokens.User.Email,
		},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{
		"id":    user.ID,
		"email": user.Email,
	})
}

func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		Email    *string `json:"email"`
		Password *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.authSvc.UpdateMe(r.Context(), user.ID, req.Email, req.Password)
	if err != nil {
		if err == domain.ErrUserExists {
			Error(w, http.StatusConflict, "user already exists")
			return
		}
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"id":    updated.ID,
		"email": updated.Email,
	})
}

func (h *AuthHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.authSvc.DeleteMe(r.Context(), user.ID); err != nil {
		Error(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	h.clearAuthCookies(w)
	JSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := r.Cookie(cookieRefresh)
	if err != nil || refreshToken.Value == "" {
		Error(w, http.StatusUnauthorized, "refresh token required")
		return
	}

	tokens, err := h.authSvc.Refresh(r.Context(), refreshToken.Value)
	if err != nil {
		if err == domain.ErrInvalidToken {
			Error(w, http.StatusUnauthorized, "invalid refresh token")
			return
		}
		Error(w, http.StatusInternalServerError, "refresh failed")
		return
	}

	h.setAuthCookies(w, tokens)
	JSON(w, http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":    tokens.User.ID,
			"email": tokens.User.Email,
		},
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	refreshToken, _ := r.Cookie(cookieRefresh)
	if refreshToken != nil && refreshToken.Value != "" {
		_ = h.authSvc.Logout(r.Context(), refreshToken.Value)
	}

	h.clearAuthCookies(w)
	JSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) setAuthCookies(w http.ResponseWriter, tokens *domain.Tokens) {
	accessMaxAge := int(h.cfg.JWTAccessTTL.Seconds())
	refreshMaxAge := int(h.cfg.JWTRefreshTTL.Seconds())

	http.SetCookie(w, &http.Cookie{
		Name:     cookieAccess,
		Value:    tokens.AccessToken,
		Path:     cookiePath,
		MaxAge:   accessMaxAge,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     cookieRefresh,
		Value:    tokens.RefreshToken,
		Path:     cookiePath,
		MaxAge:   refreshMaxAge,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieAccess,
		Value:    "",
		Path:     cookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     cookieRefresh,
		Value:    "",
		Path:     cookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
	})
}
