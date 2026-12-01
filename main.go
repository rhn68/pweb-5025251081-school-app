package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/csrf"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Gagal membaca file .env")
	}

	InitSessionStore()
	ConnectDB()

	http.HandleFunc("/", AuthMiddleware(StudentsPage))
	http.HandleFunc("/create", AuthMiddleware(CreateStudentPage))
	http.HandleFunc("/edit", AuthMiddleware(EditStudentPage))
	http.HandleFunc("/delete", AdminMiddleware(DeleteStudentPage))

	http.HandleFunc("/register", RegisterPage)
	http.HandleFunc("/login", LoginPage)
	http.HandleFunc("/logout", LogoutPage)
	http.HandleFunc("/users", AdminMiddleware(UsersPage))

	http.HandleFunc("/api/csrf-token", AuthMiddleware(CSRFTokenPage))
	http.HandleFunc("/api/students",
		AuthMiddleware(RateLimitMiddleware(APIStudentsPage)))
	http.HandleFunc("/api/students/create",
		AuthMiddleware(RateLimitMiddleware(APICreateStudent)))
	http.HandleFunc("/api/students/update",
		AuthMiddleware(RateLimitMiddleware(APIUpdateStudent)))
	http.HandleFunc("/api/students/delete",
		AdminMiddleware(RateLimitMiddleware(APIDeleteStudent)))

	fmt.Println("Server berjalan di http://localhost:8080")

	csrfMiddleware := csrf.Protect(
		[]byte(os.Getenv("CSRF_KEY")),
		csrf.Secure(false),
		csrf.Path("/"),
		csrf.TrustedOrigins([]string{
			"localhost:8080",
		}),
	)

	handler := csrfMiddleware(http.DefaultServeMux)

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
