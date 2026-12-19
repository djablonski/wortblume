package users

import (
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
)

var users = map[string]string{
	"mathemaus": "$2a$10$8gQhqfWee4NiMeT9942Yj.uWzGKs1ieFw04nd7GhZ0qBa5LjA0CJm",
	"mama": "$2a$10$upMIblhV/.D4lhfKOfHsKe50YcXXnpoZMKlmkvlBODq5fXFb/aQ2a",
	"papa": "$2a$10$c4LnAnCkLt2EaRh.aS9eouAbOHHgNjJUyo.kEFmIfXF8L4TObRl0O",
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserRegistration struct {
	Username         string `json:"username"`
	Password         string `json:"password"`
	PasswordRepeated string `json:"passwordRepeated"`
}

func Register(userRegistration UserRegistration) error {
	_, found := users[userRegistration.Username]
	if found {
		return errors.New("Benutzername schon vergeben")
	}
	
	if userRegistration.Password != userRegistration.PasswordRepeated {
		return errors.New("Passwort und Wiederholung stimmen nicht überein")
	}

	hashedPassword := hashAndSalt(userRegistration.Password)

	log.Printf("%v\n", hashedPassword)
	users[userRegistration.Username] = hashedPassword
	
	return nil
}

func Login(user User) error {
	return nil
}

func hashAndSalt(plaintext string) string {
    hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
    if err != nil {
        log.Println(err)
    }

	return string(hash)
}

func VerifyPassword(user User) error {
    passwordHash := []byte(users[user.Username])
    err := bcrypt.CompareHashAndPassword(passwordHash, []byte(user.Password))
    if err != nil {
        log.Println(err)
        return err
    }
    
    return nil
}