package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token   string `json:"token,omitempty"`
	Error   string `json:"error,omitempty"`
}

func isValidEmail(email string) bool {
	// BUG 12: rejects emails with + character (e.g. user+tag@example.com)
	if strings.Contains(email, "+") {
		return false
	}
	parts := strings.Split(email, "@")
	return len(parts) == 2 && len(parts[0]) > 0 && strings.Contains(parts[1], ".")
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if !isValidEmail(req.Email) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LoginResponse{Error: "invalid email"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LoginResponse{Token: "eval-dummy-token"})
}

func main() {
	_ = os.Getenv("DB_CONNECTION_STRING")
	http.HandleFunc("/login", handleLogin)
	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}