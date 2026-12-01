package main

import "testing"

func TestPasswordHashing(t *testing.T) {
	password := "rahasia123"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatal("Gagal membuat hash:", err)
	}

	if hashedPassword == password {
		t.Fatal("Password tidak boleh disimpan dalam bentuk asli")
	}

	if !CheckPassword(password, hashedPassword) {
		t.Fatal("Password yang benar seharusnya cocok")
	}

	if CheckPassword("passwordsalah", hashedPassword) {
		t.Fatal("Password yang salah tidak boleh cocok")
	}
}
