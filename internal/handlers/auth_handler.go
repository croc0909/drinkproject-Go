package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go-drinkproject/internal/auth"
	"go-drinkproject/internal/models"
	"go-drinkproject/internal/store"
)

// AuthHandler 負責註冊、登入，以及讀取目前登入使用者。
type AuthHandler struct {
	store     store.Store
	jwtSecret string
}

func NewAuthHandler(store store.Store, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		store:     store,
		jwtSecret: jwtSecret,
	}
}

// Register 處理 POST /api/auth/register。
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	req.Phone = strings.TrimSpace(req.Phone)
	req.Name = strings.TrimSpace(req.Name)
	if err := validateRegisterRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user, err := h.store.CreateUser(req.Phone, req.Name, passwordHash)
	if err != nil {
		if errors.Is(err, store.ErrUserAlreadyExists) {
			writeError(w, http.StatusConflict, "phone already registered")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	h.writeAuthResponse(w, http.StatusCreated, user)
}

// Login 處理 POST /api/auth/login。
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	req.Phone = strings.TrimSpace(req.Phone)
	if err := validateLoginRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, passwordHash, err := h.store.GetUserByPhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid phone or password")
		return
	}

	if !auth.CheckPassword(req.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "invalid phone or password")
		return
	}

	h.writeAuthResponse(w, http.StatusOK, user)
}

// Me 處理 GET /api/me。
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, err := h.userIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or missing token")
		return
	}

	user, ok := h.store.GetUserByID(userID)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid or missing token")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) writeAuthResponse(w http.ResponseWriter, statusCode int, user models.User) {
	token, err := auth.GenerateToken(user.ID, h.jwtSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	writeJSON(w, statusCode, models.AuthResponse{
		User:  user,
		Token: token,
	})
}

func (h *AuthHandler) userIDFromRequest(r *http.Request) (int, error) {
	authHeader := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return 0, auth.ErrInvalidToken
	}

	tokenText := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	return auth.ParseToken(tokenText, h.jwtSecret)
}

func validateRegisterRequest(req models.RegisterRequest) error {
	if strings.TrimSpace(req.Phone) == "" {
		return errors.New("phone is required")
	}
	if len(req.Phone) < 8 {
		return errors.New("phone must be at least 8 characters")
	}
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("name is required")
	}
	if len(req.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}

	return nil
}

func validateLoginRequest(req models.LoginRequest) error {
	if strings.TrimSpace(req.Phone) == "" {
		return errors.New("phone is required")
	}
	if strings.TrimSpace(req.Password) == "" {
		return errors.New("password is required")
	}

	return nil
}
