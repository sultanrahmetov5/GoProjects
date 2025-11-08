package main

import "fmt"

func main() {
	// Map — әр адамға бірнеше хобби тізімі
	hobbies := map[string][]string{
		"Али":   {"футбол", "шахмат"},
		"Айжан": {"боулинг", "жүзу", "би"},
	}

	// Жаңа хобби қосу
	hobbies["Али"] = append(hobbies["Али"], "оқу")

	// Шығару
	for name, list := range hobbies {
		fmt.Println(name, "хоббилері:", list)
	}
}
