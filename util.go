package main

import (
	"math/rand"
	"strings"
)

const (
	alphaNumeric = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	alphabets    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

func generateRandomString(length int) string {
	buffer := strings.Builder{}
	for range length {
		pos := rand.Int() % len(alphaNumeric)
		buffer.WriteByte(alphaNumeric[pos])
	}

	return buffer.String()
}

func generateUser() string {
	return generateRandomString(15)
}

func generateContent() string {
	return generateRandomString(300)
}
