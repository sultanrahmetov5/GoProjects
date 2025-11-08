package main

import (
	"fmt"
	"regexp"
)

func main() {
	text := "Менің нөмірім: +7 707 123 45 67. Ал мынау — ескі нөмірім: +7(701)8889977."

	// Телефон нөмірін табу үшін RE2 өрнегі
	re := regexp.MustCompile(`\+7[\s(]*\d{3}[\s)]*\d{3}[\s-]?\d{2}[\s-]?\d{2}`)

	// Барлық сәйкестіктерді табу
	phones := re.FindAllString(text, -1)

	// Табылған нөмірлерді шығару
	if len(phones) > 0 {
		fmt.Println("Табылған телефон нөмір(лер):")
		for _, p := range phones {
			fmt.Println(p)
		}
	} else {
		fmt.Println("Телефон нөмір табылмады.")
	}
}
