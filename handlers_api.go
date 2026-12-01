package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func APIStudentsPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id != "" {
		studentID, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "ID harus berupa angka", http.StatusBadRequest)
			return
		}

		var s Student

		err = DB.QueryRow(`
			SELECT students.id, students.name,
       			   students.email, majors.name, students.major_id
			FROM students
			LEFT JOIN majors ON students.major_id = majors.id
			WHERE students.id = ?
		`, studentID).Scan(
			&s.ID,
			&s.Name,
			&s.Email,
			&s.Major,
			&s.MajorID,
		)

		if err != nil {
			http.Error(w, "Siswa tidak ditemukan", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
		return

	} else {
		rows, err := DB.Query(`
			SELECT students.id, students.name,
				   students.email, majors.name, students.major_id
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

			err := rows.Scan(
				&s.ID,
				&s.Name,
				&s.Email,
				&s.Major,
				&s.MajorID,
			)

			if err != nil {
				http.Error(w, "Gagal membaca data siswa", http.StatusInternalServerError)
				return
			}

			students = append(students, s)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Terjadi kesalahan membaca data", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(students)
	}
}

func APICreateStudent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var student Student

	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	if student.Name == "" || student.Email == "" || student.MajorID <= 0 {
		http.Error(w, "Nama, email, dan jurusan wajib diisi", http.StatusBadRequest)
		return
	}

	result, err := DB.Exec(`
        INSERT INTO students (name, email, major_id)
        VALUES (?, ?, ?)
    `, student.Name, student.Email, student.MajorID)

	if err != nil {
		http.Error(w, "Gagal menambahkan siswa", http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Gagal mengambil ID siswa", http.StatusInternalServerError)
		return
	}

	student.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(student)
}

func APIUpdateStudent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")

	studentID, err := strconv.Atoi(id)
	if err != nil || studentID <= 0 {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	var student Student

	err = json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	if student.Name == "" || student.Email == "" || student.MajorID <= 0 {
		http.Error(w, "Nama, email, dan jurusan wajib diisi", http.StatusBadRequest)
		return
	}

	result, err := DB.Exec(`
        UPDATE students
        SET name = ?, email = ?, major_id = ?
        WHERE id = ?
    `, student.Name, student.Email, student.MajorID, studentID)

	if err != nil {
		http.Error(w, "Gagal mengubah data siswa", http.StatusInternalServerError)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Gagal memeriksa data siswa", http.StatusInternalServerError)
		return
	}

	if affected == 0 {
		http.Error(w, "Siswa tidak ditemukan atau tidak ada perubahan", http.StatusNotFound)
		return
	}

	student.ID = studentID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}

func APIDeleteStudent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")

	studentID, err := strconv.Atoi(id)
	if err != nil || studentID <= 0 {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	result, err := DB.Exec(
		"DELETE FROM students WHERE id = ?",
		studentID,
	)

	if err != nil {
		http.Error(w, "Gagal menghapus siswa", http.StatusInternalServerError)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Gagal memeriksa data siswa", http.StatusInternalServerError)
		return
	}

	if affected == 0 {
		http.Error(w, "Siswa tidak ditemukan", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Siswa berhasil dihapus",
	})
}
