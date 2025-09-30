package middlewares

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
)

func EnforceJWT(next http.Handler) http.Handler {
	fn := func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()

		if request.Header.Get("Authorization") == "" {
			http.Error(writer, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		tokenString := request.Header.Get("Authorization")

		if !strings.Contains(tokenString, "Bearer") {
			http.Error(writer, "Invalid token", http.StatusUnauthorized)
			return
		}

		tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				http.Error(writer, "Invalid token", http.StatusUnauthorized)
			}
			return []byte("secret"), nil
		})

		if err != nil {
			http.Error(writer, err.Error(), http.StatusUnauthorized)
			return
		}

		if !token.Valid {
			http.Error(writer, "Invalid token", http.StatusUnauthorized)
			return
		}

		request = request.WithContext(context.WithValue(ctx, "sub", token.Claims.(jwt.MapClaims)["sub"]))

		next.ServeHTTP(writer, request)
	}
	return http.HandlerFunc(fn)
}
