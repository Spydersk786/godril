package middleware

import (
	"net/http"
	"github.com/google/uuid"
)

func RequestIDMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Request-ID", uuid.NewString())
		handler.ServeHTTP(w,r)
	})
}