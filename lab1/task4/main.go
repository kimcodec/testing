package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

func generateRandomString(length int) string {
	if length < 4 {
		return "Ошибка! Длина должна быть минимум 4 символа."
	}

	digits := "0123456789"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	specialChars := "!#%:,.;*()[]{}<>/?@&-=+"
	allChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!#%:,.;*()[]{}<>/?@&-=+"

	digitsChar := string(digits[rand.Intn(len(digits))])
	uppercaseChar := string(uppercase[rand.Intn(len(uppercase))])
	lowercaseChar := string(lowercase[rand.Intn(len(lowercase))])
	specialChar := string(specialChars[rand.Intn(len(specialChars))])

	remainingLength := length - 4
	remainingChars := make([]byte, remainingLength)
	for i := 0; i < remainingLength; i++ {
		remainingChars[i] = allChars[rand.Intn(len(allChars))]
	}

	result := []byte{digitsChar[0], uppercaseChar[0], lowercaseChar[0], specialChar[0]}
	result = append(result, remainingChars...)
	rand.Shuffle(len(result), func(i, j int) {
		result[i], result[j] = result[j], result[i]
	})

	return string(result)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var input string
	fmt.Scanln(&input)

	length, err := strconv.Atoi(input)
	if err != nil || length < 1 {
		fmt.Println("Ошибка! Введите положительное целое число.")
		return
	}

	result := generateRandomString(length)
	fmt.Println(result)
}
