package api

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your-secret-key")

type SignInRequest struct {
	Password string `json:"password"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type Claims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	// Получаем пароль из переменной окружения
	envPassword := os.Getenv("TODO_PASSWORD")
	if envPassword == "" {
		writeJSON(w, map[string]string{"error": "Аутентификация не настроена"}, http.StatusInternalServerError)
		return
	}

	var req SignInRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка при разборе JSON: " + err.Error()}, http.StatusBadRequest)
		return
	}

	if req.Password != envPassword {
		writeJSON(w, map[string]string{"error": "Неверный пароль"}, http.StatusUnauthorized)
		return
	}

	token, err := createToken(envPassword)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка создания токена: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, TokenResponse{Token: token}, http.StatusOK)
}

// Функция для создания JWT токена
func createToken(password string) (string, error) {
	passwordHash := hashPassword(password)

	claims := &Claims{
		PasswordHash: passwordHash,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Функция для валидации JWT токена
func validateToken(tokenString string) (bool, error) {
	if tokenString == "" {
		return false, nil
	}

	envPassword := os.Getenv("TODO_PASSWORD")
	passwordHash := hashPassword(envPassword)

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return false, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.PasswordHash == passwordHash, nil
	}

	return false, nil
}

// Простая функция хэширования пароля
func hashPassword(password string) string {
	return password + "_hashed"
}

// Middleware для аутентификации
func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var tokenString string
			cookie, err := r.Cookie("token")
			if err == nil {
				tokenString = cookie.Value
			}
			valid, err := validateToken(tokenString)
			if err != nil || !valid {
				// Возвращаем ошибку авторизации 401
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}
