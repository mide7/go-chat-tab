package utils

import (
	"fmt"
	"log/slog"
	"unicode"
	// "golang.org/x/crypto/bcrypt"
)

// func HashPassword(password string) (string, error) {

// 	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 	if err != nil {
// 		return "", err
// 	}

// 	return string(hash), nil
// }

// func CheckPasswordHash(password, hash string) bool {
// 	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
// 	return err == nil
// }

func IsStrongPassword(password string) bool {

	slog.Info(fmt.Sprintf("Password length: %d", len(password)))
	slog.Info(fmt.Sprintf("HasUppercase: %t", HasUppercase(password)))
	slog.Info(fmt.Sprintf("HasLowercase: %t", HasLowercase(password)))
	slog.Info(fmt.Sprintf("HasNumber: %t", HasNumber(password)))
	slog.Info(fmt.Sprintf("HasSpecialChar: %t", HasSpecialChar(password)))

	return len(password) >= 8 && len(password) <= 64 && HasUppercase(password) && HasLowercase(password) && HasNumber(password) && HasSpecialChar(password)
}

func HasUppercase(password string) bool {
	for _, char := range password {
		if unicode.IsUpper(char) {
			return true
		}
	}
	return false
}

func HasLowercase(password string) bool {
	for _, char := range password {
		if unicode.IsLower(char) {
			return true
		}
	}
	return false
}

func HasNumber(password string) bool {
	for _, char := range password {
		if unicode.IsDigit(char) {
			return true
		}
	}
	return false
}

func HasSpecialChar(password string) bool {
	for _, char := range password {
		if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			return true
		}
	}
	return false
}
