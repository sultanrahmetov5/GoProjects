package main

import "fmt"

func main() {
	var n, m int
	fmt.Print("Матрицаның жол және баған санын енгіз: ")
	fmt.Scan(&n, &m)

	product := 1 // көбейтінді бастау үшін 1

	fmt.Println("Элементтерді енгіз:")
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			var x int
			fmt.Scan(&x)
			product = product * x
		}
	}

	fmt.Println("Матрицаның барлық элементтерінің көбейтіндісі:", product)
}
