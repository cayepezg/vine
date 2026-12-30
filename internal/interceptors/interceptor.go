package interceptors

import (
	"log"
	"net/http"
)

func ResponseContentTypeInterceptor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Metodo: %s, URI: %s", r.Method, r.RequestURI)

		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
