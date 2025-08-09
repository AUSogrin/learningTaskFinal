package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthRequest struct {
	Password string `json:"password"`
}

type Claims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

func SignInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		writeJSONError(w, "Authentication not configured", http.StatusInternalServerError)
		return
	}

	if req.Password != password {
		writeJSONError(w, "INCORRECT PASSWORD", http.StatusUnauthorized)
		return
	}

	token, err := GenerateToken(password)
	if err != nil {
		writeJSONError(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(8 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, map[string]string{"token": token}, http.StatusOK)
}

func GenerateToken(password string) (string, error) {
	hasher := sha256.New()
	hasher.Write([]byte(password))
	passwordHash := hex.EncodeToString(hasher.Sum(nil))

	claims := Claims{
		PasswordHash: passwordHash,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("TODO_PASSWORD")))
}

func ValidateToken(tokenString string) (bool, error) {
	currentPassword := os.Getenv("TODO_PASSWORD")
	if currentPassword == "" {
		return true, nil
	}

	hasher := sha256.New()
	hasher.Write([]byte(currentPassword))
	currentPasswordHash := hex.EncodeToString(hasher.Sum(nil))

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(currentPassword), nil
	})

	if err != nil {
		return false, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.PasswordHash == currentPasswordHash, nil
	}

	return false, errors.New("invalid token")
}
