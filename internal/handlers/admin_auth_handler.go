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

// AdminAuthHandler 負責後台管理員登入。
type AdminAuthHandler struct {
	store     store.Store
	jwtSecret string
}

func NewAdminAuthHandler(store store.Store, jwtSecret string) *AdminAuthHandler {
	return &AdminAuthHandler{
		store:     store,
		jwtSecret: jwtSecret,
	}
}

// Login 處理 POST /api/admin/login。
func (h *AdminAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.AdminLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if err := validateAdminLoginRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	admin, passwordHash, err := h.store.GetAdminByEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if !auth.CheckPassword(req.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if err := h.store.UpdateAdminLastLogin(admin.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update last login")
		return
	}

	token, err := auth.GenerateSubjectToken("admin", admin.ID, h.jwtSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	writeJSON(w, http.StatusOK, models.AdminAuthResponse{
		Admin: admin,
		Token: token,
	})
}

func validateAdminLoginRequest(req models.AdminLoginRequest) error {
	if strings.TrimSpace(req.Email) == "" {
		return errors.New("email is required")
	}
	if strings.TrimSpace(req.Password) == "" {
		return errors.New("password is required")
	}

	return nil
}
