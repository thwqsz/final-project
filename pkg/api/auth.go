package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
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
		return false, errors.New("Пустой токен")
	}

	if password == "" {
		return false, errors.New("Пустой пароль")
	}

	claims := &Claims{}

	keyFunc := func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("неправильный метод подписания")
		}
		keySum := sha256.Sum256([]byte("todoapp-sign:" + password))
		return keySum[:], nil
	}

	parsed, err := jwt.ParseWithClaims(token, claims, keyFunc)
	if err != nil {
		return false, err
	}
	if parsed == nil || !parsed.Valid {
		return false, errors.New("невалидный токен")
	}
	sum := sha256.Sum256([]byte("todoapp:" + password))
	wantPH := hex.EncodeToString(sum[:])

	if subtle.ConstantTimeCompare([]byte(claims.PH), []byte(wantPH)) != 1 {
		return false, errors.New("password hash mismatch")
	}
	return true, nil
}

func auth(next http.HandlerFunc, pass string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(pass) > 0 {
			var token string
			cookie, err := r.Cookie("token")
			if err == nil {
				token = cookie.Value
			}
			var valid bool
			valid, err = validToken(token, pass)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, errResponse{
					Error: err.Error(),
				})
				return
			}
			if !valid {
				writeJSON(w, http.StatusUnauthorized, errResponse{
					Error: "ошибка авторизации",
				})
				return
			}
		}
		next(w, r)
	})

}

func signinHandler(password string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, errResponse{
				Error: "Неверный метод",
			})
			return
		}
		var user_pass signInReq
		err := json.NewDecoder(r.Body).Decode(&user_pass)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errResponse{
				Error: err.Error(),
			})
			return
		}
		if user_pass.Password == password {
			token, err := tokenMake(password)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, errResponse{
					Error: err.Error(),
				})
				return
			}
			writeJSON(w, http.StatusOK, successAuth{
				Token: token,
			})
		} else {
			writeJSON(w, http.StatusUnauthorized, errResponse{
				Error: "Неправильный пароль",
			})
		}
		return
	}

}
