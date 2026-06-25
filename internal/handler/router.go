package handler

import (
	"net/http"

	"notes-management-api/internal/middleware"

	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(authHandler *AuthHandler, noteHandler *NoteHandler, authMiddleware func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	protectedNotes := authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/notes" && r.Method == http.MethodPost:
			noteHandler.Create(w, r)
		case r.URL.Path == "/notes" && r.Method == http.MethodGet:
			noteHandler.List(w, r)
		case r.URL.Path != "/notes" && r.Method == http.MethodGet:
			noteHandler.Get(w, r)
		case r.URL.Path != "/notes" && r.Method == http.MethodPut:
			noteHandler.Update(w, r)
		case r.URL.Path != "/notes" && r.Method == http.MethodDelete:
			noteHandler.Delete(w, r)
		default:
			http.NotFound(w, r)
		}
	}))

	mux.Handle("/notes", protectedNotes)
	mux.Handle("/notes/", protectedNotes)

	return middleware.Logger(withJSONNotFound(mux))
}

func withJSONNotFound(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		next.ServeHTTP(w, r)
	})
}
