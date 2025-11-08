package main

import "fmt"

func main() {
	// Map құрамыз: ат → ұпай
	points := map[string]int{
		"Али":    45,
		"Сұлтан": 88,
		"Аружан": 73,
		"Бек":    90,
		"Марат":  67,
	}

	// Барлық ұпайларды қосу үшін айнымалы
	sum := 0.0

	// Барлық элементтерді санаймыз
	count := 0

	// Барлық мәндерді қосу
	for _, value := range points {
		sum += float64(value)
		count++
	}

	// Орташа мәнді табу
	average := sum / float64(count)

	// Нәтиже шығару
	fmt.Printf("Барлығы %d адам.\n", count)
	fmt.Printf("Орташа ұпай: %.2f\n", average)
}
