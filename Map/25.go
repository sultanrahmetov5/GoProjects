package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "go is fun and easy to learn"
	words := strings.Fields(text) // сөйлемді сөздерге бөлу

	groups := make(map[int][]string)

	for _, word := range words {
		length := len(word)
		groups[length] = append(groups[length], word)
	}

	// Нәтижені шығару
	for length, list := range groups {
		fmt.Printf("%d әріптен тұратын сөздер: %v\n", length, list)
	}
}
