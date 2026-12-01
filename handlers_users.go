package main

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/gorilla/csrf"
)

func CreateUser(username, password, role string) error {
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return err
	}

	_, err = DB.Exec(
		"INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
		username,
		hashedPassword,
		role,
	)

	if err != nil {
		return fmt.Errorf("gagal membuat user: %w", err)
	}

	return nil
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/register.html")
		if err != nil {
			http.Error(w, "Gagal memuat halaman register", 500)
			return
		}

		data := struct {
			CSRF template.HTML
		}{
			CSRF: csrf.TemplateField(r),
		}

		tmpl.Execute(w, data)
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Error(w, "Username dan password wajib diisi", http.StatusBadRequest)
			return
		}

		err := CreateUser(username, password, "Staff")
		if err != nil {
			http.Error(w, "Gagal membuat akun: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func LoginUser(username, password string) (string, bool) {
	var hashedPassword string
	var role string

	err := DB.QueryRow(
		"SELECT password, role FROM users WHERE username = ?",
		username,
	).Scan(&hashedPassword, &role)

	if err != nil {
		return "", false
	}

	if !CheckPassword(password, hashedPassword) {
		return "", false
	}

	return role, true
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, "Gagal memuat halaman login", 500)
			return
		}

		data := struct {
			CSRF template.HTML
		}{
			CSRF: csrf.TemplateField(r),
		}

		tmpl.Execute(w, data)
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		role, success := LoginUser(username, password)

		if !success {
			http.Error(w, "Username atau password salah", http.StatusUnauthorized)
			return
		}

		err := CreateSession(w, r, username, role)
		if err != nil {
			fmt.Println("ERROR CREATE SESSION:", err)
			http.Error(w, "Gagal membuat session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func LogoutPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := DeleteSession(w, r)
	if err != nil {
		http.Error(w, "Gagal logout", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func UsersPage(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query(
		"SELECT id, username, role FROM users ORDER BY id",
	)
	if err != nil {
		http.Error(w, "Gagal mengambil data pengguna", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type User struct {
		ID       int
		Username string
		Role     string
	}

	var users []User

	for rows.Next() {
		var user User

		err := rows.Scan(&user.ID, &user.Username, &user.Role)
		if err != nil {
			http.Error(w, "Gagal membaca data pengguna", http.StatusInternalServerError)
			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Gagal membaca data pengguna", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/users.html")
	if err != nil {
		http.Error(w, "Gagal membuka halaman pengguna", http.StatusInternalServerError)
		return
	}

	data := struct {
		Users []User
		CSRF  template.HTML
	}{
		Users: users,
		CSRF:  csrf.TemplateField(r),
	}

	tmpl.Execute(w, data)
}
