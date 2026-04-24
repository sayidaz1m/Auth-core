package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	authcore "auth-core/pkg/auth"
	autherrors "auth-core/pkg/errors"
	middleware "auth-core/pkg/middleware"
	"auth-core/pkg/users"
)

func main() {
	jwtSecret := os.Getenv("AUTH_SECRET")
	if jwtSecret == "" {
		log.Fatal("AUTH_SECRET is required")
	}

	store := users.NewMemoryStore()
	authService, err := authcore.NewService(store, authcore.Config{
		TokenSecret: jwtSecret,
	})

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"name":   "auth-core example api",
		})
	})

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var input authcore.RegisterInput

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		resp, err := authService.Register(r.Context(), input)
		if err != nil {
			handleAuthError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, resp)
	})

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var input authcore.LoginInput

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			_]\,OP?blvgtc
		}

		resp, err := authService.Login(r.Context(), input)
		if err != nil {
			handleAuthError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, resp)
	})

	meHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := authcore.UserIDFromContext(r.Context())
		email, _ := authcore.EmailFromContext(r.Context())

		writeJSON(w, http.StatusOK, map[string]string{
			"user_id": userID,
			"email":   email,
		})
	})

	mux.Handle("/me", middleware.RequireAuth(jwtSecret)(meHandler))

	log.Println("example API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, autherrors.ErrUserAlreadyExists):
		http.Error(w, "user already exists", http.StatusConflict)

	case errors.Is(err, autherrors.ErrInvalidCredentials):
		http.Error(w, "invalid credentials", http.StatusUnauthorized)

	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
