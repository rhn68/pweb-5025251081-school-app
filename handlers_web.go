package main

import (
	"html/template"
	"net/http"

	"github.com/gorilla/csrf"
)

type Student struct {
	ID      int
	Name    string
	Email   string
	Major   string
	MajorID int
}

func StudentsPage(w http.ResponseWriter, r *http.Request) {
	rows, err := DB.Query(`
        SELECT students.id, students.name,
               students.email, majors.name
        FROM students
        LEFT JOIN majors ON students.major_id = majors.id
    `)

	if err != nil {
		http.Error(w, "Gagal mengambil data siswa", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student

		err := rows.Scan(&s.ID, &s.Name, &s.Email, &s.Major)
		if err != nil {
			http.Error(w, "Gagal membaca data siswa", http.StatusInternalServerError)
			return
		}

		students = append(students, s)
	}

	role, err := GetRole(r)
	if err != nil {
		http.Error(w, "Gagal membaca role pengguna", http.StatusInternalServerError)
		return
	}

	data := struct {
		Students []Student
		Role     string
		CSRF     template.HTML
	}{
		Students: students,
		Role:     role,
		CSRF:     csrf.TemplateField(r),
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Gagal memuat halaman", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func CreateStudentPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := DB.Query("SELECT id, name FROM majors")
		if err != nil {
			http.Error(w, "Gagal mengambil jurusan", 500)
			return
		}
		defer rows.Close()

		var majors []struct {
			ID   int
			Name string
		}

		for rows.Next() {
			var m struct {
				ID   int
				Name string
			}

			if err := rows.Scan(&m.ID, &m.Name); err != nil {
				http.Error(w, "Gagal membaca jurusan", 500)
				return
			}

			majors = append(majors, m)
		}

		tmpl, err := template.ParseFiles("templates/create.html")
		if err != nil {
			http.Error(w, "Gagal memuat form", 500)
			return
		}

		data := struct {
			Majors []struct {
				ID   int
				Name string
			}
			CSRF template.HTML
		}{
			Majors: majors,
			CSRF:   csrf.TemplateField(r),
		}

		tmpl.Execute(w, data)
		return
	}

	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		email := r.FormValue("email")
		majorID := r.FormValue("major_id")

		_, err := DB.Exec(
			"INSERT INTO students (name, email, major_id) VALUES (?, ?, ?)",
			name, email, majorID,
		)

		if err != nil {
			http.Error(w, "Gagal menambahkan siswa", 500)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func EditStudentPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		id := r.URL.Query().Get("id")

		var student Student

		err := DB.QueryRow(`
            SELECT students.id, students.name,
                   students.email, students.major_id
            FROM students
            WHERE students.id = ?
        `, id).Scan(
			&student.ID,
			&student.Name,
			&student.Email,
			&student.MajorID,
		)

		if err != nil {
			http.Error(w, "Siswa tidak ditemukan", 404)
			return
		}

		rows, err := DB.Query("SELECT id, name FROM majors")
		if err != nil {
			http.Error(w, "Gagal mengambil jurusan", 500)
			return
		}
		defer rows.Close()

		type Major struct {
			ID   int
			Name string
		}

		var majors []Major

		for rows.Next() {
			var m Major
			if err := rows.Scan(&m.ID, &m.Name); err != nil {
				http.Error(w, "Gagal membaca jurusan", 500)
				return
			}
			majors = append(majors, m)
		}

		data := struct {
			Student
			MajorID int
			Majors  []Major
			CSRF    template.HTML
		}{
			Student: student,
			MajorID: student.MajorID,
			Majors:  majors,
			CSRF:    csrf.TemplateField(r),
		}

		tmpl, err := template.ParseFiles("templates/edit.html")
		if err != nil {
			http.Error(w, "Gagal memuat halaman", 500)
			return
		}

		tmpl.Execute(w, data)
		return
	}

	if r.Method == http.MethodPost {
		id := r.FormValue("id")
		name := r.FormValue("name")
		email := r.FormValue("email")
		majorID := r.FormValue("major_id")

		_, err := DB.Exec(`
            UPDATE students
            SET name = ?, email = ?, major_id = ?
            WHERE id = ?
        `, name, email, majorID, id)

		if err != nil {
			http.Error(w, "Gagal mengubah siswa", 500)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func DeleteStudentPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")

	_, err := DB.Exec(
		"DELETE FROM students WHERE id = ?",
		id,
	)

	if err != nil {
		http.Error(w, "Gagal menghapus siswa", 500)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
