package main

import (
	"fmt"
	"math"
)

// CircleMetrics берілген радиусқа сәйкес (area, perimeter) қайтарады.
// Егер radius теріс болса, 0, 0 қайтарады — бұл қарапайым қорғау.
func CircleMetrics(radius float64) (area, perimeter float64) {
	if radius < 0 {
		return 0, 0
	}
	area = math.Pi * radius * radius // A = πr²
	perimeter = 2 * math.Pi * radius // P = 2πr
	return
}

func main() {
	r := 3.5
	a, p := CircleMetrics(r)
	fmt.Printf("Радиус: %.2f\n", r)
	fmt.Printf("Аудан: %.6f\n", a)
	fmt.Printf("Ұзындық (периметр): %.6f\n", p)

	// Тест: теріс радиус
	a2, p2 := CircleMetrics(-1)
	fmt.Println("Теріс радиус үшін:", a2, p2) // 0 0
}
