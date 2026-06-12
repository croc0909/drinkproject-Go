package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

const passwordHashVersion = "sha256"

// HashPassword 會替密碼產生 salt，再用 SHA-256 保存雜湊結果。
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := hashPasswordWithSalt(password, salt)
	return fmt.Sprintf(
		"%s$%s$%s",
		passwordHashVersion,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// CheckPassword 比對前端送來的密碼是否符合資料庫保存的雜湊。
func CheckPassword(password string, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 3 || parts[0] != passwordHashVersion {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}

	actualHash := hashPasswordWithSalt(password, salt)
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1
}

func hashPasswordWithSalt(password string, salt []byte) []byte {
	hasher := sha256.New()
	hasher.Write(salt)
	hasher.Write([]byte(password))
	return hasher.Sum(nil)
}
