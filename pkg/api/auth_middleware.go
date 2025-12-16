package api

import (
    "net/http"
    "os"
    "strings"

    "github.com/golang-jwt/jwt/v4"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {

        if os.Getenv("TODO_PASSWORD") == "" {
            next(w, r)
            return
        }

        var tokenString string

        cookie, err := r.Cookie("token")
        if err == nil {
            tokenString = cookie.Value
        }

        if tokenString == "" {
            authHeader := r.Header.Get("Authorization")
            if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
                tokenString = strings.TrimPrefix(authHeader, "Bearer ")
            }
        }

        if tokenString == "" {
            http.Error(w, "Authentification required", http.StatusUnauthorized)
            return
        }

        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, jwt.NewValidationError("неожиданный метод подписи", jwt.ValidationErrorSignatureInvalid)
            }
            return jwtSecret, nil
        })

        if err != nil || !token.Valid {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        next(w, r)
    }
}