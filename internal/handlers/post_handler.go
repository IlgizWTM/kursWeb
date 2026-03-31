package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gamerant/backend/internal/domain"
	"gamerant/backend/internal/middleware"
	"gamerant/backend/internal/service"

	"github.com/gorilla/mux"
)

type PostHandler struct {
	postSvc domain.PostService
}

func NewPostHandler(postSvc domain.PostService) *PostHandler {
	return &PostHandler{postSvc: postSvc}
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
	var userID *int64
	if u, ok := r.Context().Value(middleware.UserContextKey).(*domain.User); ok && u != nil {
		userID = &u.ID
	}

	posts, err := h.postSvc.List(r.Context(), userID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to list posts")
		return
	}

	result := make([]map[string]interface{}, len(posts))
	for i, p := range posts {
		result[i] = map[string]interface{}{
			"id":         p.ID,
			"userId":     p.UserID,
			"gameTitle":  p.GameTitle,
			"content":    p.Content,
			"likes":      p.LikesCount,
			"likedByMe":  p.LikedByUser,
			"createdAt":  p.CreatedAt,
		}
	}
	JSON(w, http.StatusOK, result)
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		GameTitle string `json:"gameTitle"`
		Content   string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.GameTitle == "" || req.Content == "" {
		Error(w, http.StatusBadRequest, "gameTitle and content required")
		return
	}

	post, err := h.postSvc.Create(r.Context(), user.ID, req.GameTitle, req.Content)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to create post")
		return
	}

	JSON(w, http.StatusCreated, map[string]interface{}{
		"id":         post.ID,
		"userId":     post.UserID,
		"gameTitle":  post.GameTitle,
		"content":    post.Content,
		"likes":      0,
		"likedByMe":  false,
		"createdAt":  post.CreatedAt,
	})
}

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	postID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	var req struct {
		GameTitle string `json:"gameTitle"`
		Content   string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	post, err := h.postSvc.Update(r.Context(), postID, user.ID, req.GameTitle, req.Content)
	if err != nil {
		if err == domain.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		if err == service.ErrPostNotFound {
			Error(w, http.StatusNotFound, "post not found")
			return
		}
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"id":         post.ID,
		"userId":     post.UserID,
		"gameTitle":  post.GameTitle,
		"content":    post.Content,
		"likes":      post.LikesCount,
		"likedByMe":  post.LikedByUser,
		"createdAt":  post.CreatedAt,
	})
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	postID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	if err := h.postSvc.Delete(r.Context(), postID, user.ID); err != nil {
		if err == domain.ErrForbidden {
			Error(w, http.StatusForbidden, "forbidden")
			return
		}
		if err == service.ErrPostNotFound {
			Error(w, http.StatusNotFound, "post not found")
			return
		}
		Error(w, http.StatusInternalServerError, "failed to delete post")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *PostHandler) Like(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	postID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	if err := h.postSvc.Like(r.Context(), postID, user.ID); err != nil {
		Error(w, http.StatusInternalServerError, "failed to like post")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "liked"})
}

func (h *PostHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	postID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid post id")
		return
	}

	if err := h.postSvc.Unlike(r.Context(), postID, user.ID); err != nil {
		Error(w, http.StatusInternalServerError, "failed to unlike post")
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "unliked"})
}
