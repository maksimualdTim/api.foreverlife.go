package service

import "testing"

func TestPasswordHash(t *testing.T) {
	password := "some-secure-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password {
		t.Fatal("password stored as plaintext")
	}

	valid, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !valid {
		t.Fatal("password should match")
	}

	valid, err = VerifyPassword("wrong-password", hash)
	if err != nil {
		t.Fatal(err)
	}

	if valid {
		t.Fatal("wrong password should not match")
	}
}
