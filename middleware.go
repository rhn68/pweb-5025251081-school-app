package main

import "net/http"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username, err := GetSession(r)

		if err != nil || username == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}

func AdminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		role, err := GetRole(r)

		if err != nil || role != "Admin" {
			http.Error(w, "Akses ditolak! Khusus Admin.", http.StatusForbidden)
			return
		}

		next(w, r)
	})
}
