package main

import (
	"fmt"
	"unicode"
)

func main() {
	text := "Менің номерім 87051234567 және 2025 жылы оқимын."

	count := 0 // цифрларды санау үшін

	for _, char := range text {
		if unicode.IsDigit(char) {
			count++
		}
	}

	fmt.Println("Мәтіндегі цифр саны:", count)
}
