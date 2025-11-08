package main

import "fmt"

// SumMatrix функциясы — матрицаның барлық элементтерінің қосындысын табады
func SumMatrix(matrix [][]int) int {
	sum := 0
	// Сыртқы цикл — жолдар бойынша жүреді
	for i := 0; i < len(matrix); i++ {
		// Ішкі цикл — бағандар бойынша жүреді
		for j := 0; j < len(matrix[i]); j++ {
			sum += matrix[i][j]
		}
	}
	return sum
}

func main() {
	// Мысал ретінде 2x3 өлшемді матрица құрамыз
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}

	// Қосындысын табу
	total := SumMatrix(matrix)
	fmt.Println("Матрицаның элементтерінің қосындысы:", total)
}
