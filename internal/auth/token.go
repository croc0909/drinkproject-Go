package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const tokenTTL = 24 * time.Hour

var ErrInvalidToken = errors.New("invalid token")

// GenerateToken 建立一個給 App 放在 Authorization: Bearer 的登入 token。
func GenerateToken(userID int, secret string) (string, error) {
	expiresAt := time.Now().Add(tokenTTL).Unix()
	payload := fmt.Sprintf("%d:%d", userID, expiresAt)
	signature := sign(payload, secret)

	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + signature, nil
}

// ParseToken 驗證 token 簽章與期限，成功時回傳 user id。
func ParseToken(tokenText string, secret string) (int, error) {
	parts := strings.Split(tokenText, ".")
	if len(parts) != 2 {
		return 0, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, ErrInvalidToken
	}

	payload := string(payloadBytes)
	expectedSignature := sign(payload, secret)
	if subtleCompare(parts[1], expectedSignature) == false {
		return 0, ErrInvalidToken
	}

	payloadParts := strings.Split(payload, ":")
	if len(payloadParts) != 2 {
		return 0, ErrInvalidToken
	}

	userID, err := strconv.Atoi(payloadParts[0])
	if err != nil {
		return 0, ErrInvalidToken
	}

	expiresAt, err := strconv.ParseInt(payloadParts[1], 10, 64)
	if err != nil {
		return 0, ErrInvalidToken
	}
	if time.Now().Unix() > expiresAt {
		return 0, ErrInvalidToken
	}

	return userID, nil
}

func sign(payload string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func subtleCompare(a string, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}
