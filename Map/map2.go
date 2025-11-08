package main

import "fmt"

func main() {
	// Бірінші map
	map1 := map[string]int{
		"Алма":   10,
		"Банан":  20,
		"Алмұрт": 30,
	}

	// Екінші map
	map2 := map[string]int{
		"Банан": 20,
		"Шие":   15,
		"Алма":  10,
	}

	// Ортақ элементтерді сақтау үшін жаңа map құрамыз
	common := make(map[string]int)

	// Бірінші map-тағы әр элементті тексереміз
	for key, value := range map1 {
		if v, ok := map2[key]; ok && v == value {
			common[key] = value
		}
	}

	// Нәтижені шығару
	fmt.Println("Ортақ элементтер:")
	for key, value := range common {
		fmt.Println(key, "-", value)
	}
}
