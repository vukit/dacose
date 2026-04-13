package middlewares

import (
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func BasicAuth(realm string, creds map[string]string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			user, pass, ok := req.BasicAuth()
			if !ok {
				basicAuthFailed(resp, realm)

				return
			}

			credPass, credUserOk := creds[user]
			if !credUserOk {
				basicAuthFailed(resp, realm)

				return
			}

			if bcrypt.CompareHashAndPassword([]byte(credPass), []byte(pass)) != nil {
				basicAuthFailed(resp, realm)

				return
			}

			next.ServeHTTP(resp, req)
		})
	}
}

func basicAuthFailed(w http.ResponseWriter, realm string) {
	w.Header().Add("WWW-Authenticate", fmt.Sprintf(`Basic realm=%q`, realm))
	w.WriteHeader(http.StatusUnauthorized)
}
