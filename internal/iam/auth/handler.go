package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/wunlight/amigo/internal/iam/token"
	"github.com/wunlight/amigo/internal/shared/json"
)

type Handler struct {
	auth   *Service
	token  *token.Service
	logger *slog.Logger
}

func NewHandler(auth *Service, token *token.Service, logger *slog.Logger) *Handler {
	return &Handler{auth: auth, token: token, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("GET /auth/me", h.Me)
	mux.HandleFunc("POST /auth/logout", h.Logout)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.Decode(w, r, &req); err != nil {
		h.logger.Warn(
			"failed to decode login request",
			"err", err,
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
		)
		json.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.auth.Login(r.Context(), req)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	accessToken, err := h.token.Generate(user.ID, user.Username)
	if err != nil {
		json.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
		MaxAge:   24 * 60 * 60,
	})

	json.WriteResponse(w, http.StatusOK, user)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("access_token")
	if err != nil {
		h.logger.Error("no access token", "error", err)
		json.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	claims, err := h.token.Validate(cookie.Value)
	if err != nil {
		h.logger.Error("failed token validation", "error", err)
		json.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	json.WriteResponse(w, http.StatusOK, UserResponse{
		ID:       claims.UserID,
		Username: claims.Username,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	json.WriteResponse(w, http.StatusOK, map[string]string{
		"message": "logged out",
	})
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case err == ErrInvalidCredentials:
		json.WriteError(w, http.StatusUnauthorized, "invalid credentials")
	default:
		h.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		json.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
