package utils

import (
	"math/rand"
	"strconv"
	"strings"
)

// Generate digits between 0 - 9  and returns an otp of length (len)
func GenerateOtp(len int) string {
	var sb strings.Builder
	for i := 0; i < len; i++ {
		digit := rand.Intn(10)
		sb.WriteString(strconv.Itoa(digit))
	}

	return sb.String()
}
