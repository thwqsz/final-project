package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type successAuth struct {
	Token string `json:"token"`
}

type signInReq struct {
	Password string `json:"password"`
}

type Claims struct {
	PH string `json:"ph"`
	jwt.RegisteredClaims
}

func tokenMake(password string) (string, error) {
	sum := sha256.Sum256([]byte("todoapp:" + password))
	ph := hex.EncodeToString(sum[:])
	now := time.Now()
	exp := now.Add(time.Hour * 8)
	claims := Claims{
		PH: ph,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	keySum := sha256.Sum256([]byte("todoapp-sign:" + password))
	signKey := keySum[:]
	signed, err := t.SignedString(signKey)
	if err != nil {
		return "", err
	}
	return signed, nil
}

func validToken(token string, password string) (bool, error) {
	if token == "" {
		return false, fmt.Errorf("Пустой токен")
	}

	if password == "" {
		return false, fmt.Errorf("Пустой пароль")
	}

	claims := &Claims{}

	keyFunc := func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("неправильный метод подписания")
		}
		keySum := sha256.Sum256([]byte("todoapp-sign:" + password))
		return keySum[:], nil
	}

	parsed, err := jwt.ParseWithClaims(token, claims, keyFunc)
	if err != nil {
		return false, err
	}
	if parsed == nil || !parsed.Valid {
		return false, fmt.Errorf("невалидный токен")
	}
	sum := sha256.Sum256([]byte("todoapp:" + password))
	wantPH := hex.EncodeToString(sum[:])

	if subtle.ConstantTimeCompare([]byte(claims.PH), []byte(wantPH)) != 1 {
		return false, fmt.Errorf("password hash mismatch")
	}
	return true, nil
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var token string
			cookie, err := r.Cookie("token")
			if err == nil {
				token = cookie.Value
			}

			var valid bool
			valid, err = validToken(token, pass)
			if err != nil {
				writeJSON(w, 401, errResponse{
					Error: err.Error(),
				})
				return
			}
			if !valid {
				writeJSON(w, 401, errResponse{
					Error: "ошибка авторизации",
				})
				return
			}
		}
		next(w, r)
	})

}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errResponse{
			Error: "Неверный метод",
		})
		return
	}
	password := os.Getenv("TODO_PASSWORD")
	var user_pass signInReq
	err := json.NewDecoder(r.Body).Decode(&user_pass)
	if err != nil {
		writeJSON(w, 400, errResponse{
			Error: err.Error(),
		})
		return
	}
	if user_pass.Password == password {
		token, err := tokenMake(password)
		if err != nil {
			writeJSON(w, 500, errResponse{
				Error: err.Error(),
			})
			return
		}
		writeJSON(w, 200, successAuth{
			Token: token,
		})
	} else {
		writeJSON(w, 401, errResponse{
			Error: "Неправильный пароль",
		})
	}
	return

}
