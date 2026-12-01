package main

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/csrf"
)

func CSRFTokenPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"csrf_token": csrf.Token(r),
	})
}
