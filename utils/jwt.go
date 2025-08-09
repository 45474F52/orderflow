package utils

import (
	"context"
	"net/http"
	"orderflow/helpers"
	"orderflow/models"
	"slices"
	"strings"

	"github.com/dgrijalva/jwt-go"
)

var JwtAuthentication = func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		whiteList := []string{"/api/user/new", "/api/user/login"}
		requestPath := r.URL.Path

		if slices.Contains(whiteList, requestPath) {
			next.ServeHTTP(w, r)
			return
		}

		//var respone map[string]any
		tokenHeader := r.Header.Get("Authorization")

		if tokenHeader == "" {
			//respone = Message(false, "Missing auth token!")
			w.WriteHeader(http.StatusForbidden)
			w.Header().Add("Content-Type", "application/json")
			//Respond(w, respone)
			return
		}

		rawToken := strings.Split(tokenHeader, " ")
		if len(rawToken) != 2 {
			//respone = Message(false, "Invalid auth token!")
			w.WriteHeader(http.StatusForbidden)
			w.Header().Add("Content-Type", "application/json")
			//Respond(w, respone)
			return
		}

		tokenPart := rawToken[1]
		tk := &models.Token{}

		token, err := jwt.ParseWithClaims(tokenPart, tk, func(token *jwt.Token) (any, error) {
			word := helpers.GetConfig().Bearer.Word
			data := []byte(word)
			return data, nil
		})

		if err != nil {
			//respone = Message(false, "Malformed authentication token!")
			w.WriteHeader(http.StatusForbidden)
			w.Header().Add("Content-Type", "application/json")
			//Respond(w, respone)
			return
		}

		if !token.Valid {
			//respone = Message(false, "Token is not valid!")
			w.WriteHeader(http.StatusForbidden)
			w.Header().Add("Content-Type", "application/json")
			//Respond(w, respone)
			return
		}

		ctx := context.WithValue(r.Context(), models.RequestUserId, tk.UserId)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
