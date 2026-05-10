package util

import (
	"math/rand"
	"strconv"
	"time"
)

// GenerateCardNumber генерирует валидный номер карты (16 цифр) по алгоритму Луна
// Используется префикс "4" (Visa) + случайные цифры + контрольная сумма
func GenerateCardNumber() string {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	prefix := "4"
	length := 15

	digits := make([]int, length)
	for i := 0; i < length; i++ {
		digits[i] = rnd.Intn(10)
	}

	prefixDigits := make([]int, len(prefix))
	for i, ch := range prefix {
		prefixDigits[i], _ = strconv.Atoi(string(ch))
	}

	allDigits := append(prefixDigits, digits...)

	checkDigit := calculateLuhnCheckDigit(allDigits)

	number := prefix
	for _, d := range digits {
		number += strconv.Itoa(d)
	}
	number += strconv.Itoa(checkDigit)

	return number
}

// calculateLuhnCheckDigit вычисляет контрольную цифру по алгоритму Луна
func calculateLuhnCheckDigit(digits []int) int {
	sum := 0
	for i := len(digits) - 1; i >= 0; i-- {
		digit := digits[i]
		if (len(digits)-i)%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit = digit - 9
			}
		}
		sum += digit
	}

	checkDigit := (10 - (sum % 10)) % 10
	return checkDigit
}
