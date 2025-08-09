package api

import (
	"net/http"
	"os"
)

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var jwt string
			cookie, err := r.Cookie("token")
			if err == nil {
				jwt = cookie.Value
			}
			var valid bool
			if jwt != "" {
				var err error
				valid, err = ValidateToken(jwt)

				if err != nil {
					valid = false
				}
			}
			if !valid {
				writeJSONError(w, "Authentification required", http.StatusUnauthorized)
			}
		}
		next(w, r)
	})
}
