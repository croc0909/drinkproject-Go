package handlers

import (
	"net/http"
	"strings"

	"go-drinkproject/internal/auth"
)

func userIDFromRequest(r *http.Request, jwtSecret string) (int, error) {
	authHeader := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return 0, auth.ErrInvalidToken
	}

	tokenText := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	return auth.ParseToken(tokenText, jwtSecret)
}

func adminIDFromRequest(r *http.Request, jwtSecret string) (int, error) {
	authHeader := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return 0, auth.ErrInvalidToken
	}

	tokenText := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	return auth.ParseSubjectToken(tokenText, jwtSecret, "admin")
}
