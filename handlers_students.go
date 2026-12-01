package main

import (
	"fmt"
)

func GetStudents() {
	rows, err := DB.Query(`
        SELECT students.id, students.name, students.email, majors.name
        FROM students
        LEFT JOIN majors ON students.major_id = majors.id
    `)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	defer rows.Close()

	for rows.Next() {
		var id int
		var name, email, major string

		err := rows.Scan(&id, &name, &email, &major)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Printf("%d | %s | %s | %s\n", id, name, email, major)
	}
}

func CreateStudent(name, email string, majorID int) {
	query := `
        INSERT INTO students (name, email, major_id)
        VALUES (?, ?, ?)
    `

	_, err := DB.Exec(query, name, email, majorID)

	if err != nil {
		fmt.Println("Gagal menambahkan siswa:", err)
		return
	}

	fmt.Println("Siswa berhasil ditambahkan!")
}

func UpdateStudent(id int, name, email string, majorID int) {
	query := `
        UPDATE students
        SET name = ?, email = ?, major_id = ?
        WHERE id = ?
    `

	result, err := DB.Exec(query, name, email, majorID, id)

	if err != nil {
		fmt.Println("Gagal mengubah siswa:", err)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if affected == 0 {
		fmt.Println("Siswa tidak ditemukan atau tidak ada perubahan.")
		return
	}

	fmt.Println("Siswa berhasil diubah!")
}

func DeleteStudent(id int) {
	query := `DELETE FROM students WHERE id = ?`

	result, err := DB.Exec(query, id)
	if err != nil {
		fmt.Println("Gagal menghapus siswa:", err)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if affected == 0 {
		fmt.Println("Siswa tidak ditemukan.")
		return
	}

	fmt.Println("Siswa berhasil dihapus!")
}
