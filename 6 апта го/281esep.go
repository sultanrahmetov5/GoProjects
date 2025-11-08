package main

import "fmt"

func main() {
	slice := []int{1, 2, 3, 4, 5}

	for i := 0; i < len(slice); i++ {
		slice[i] = slice[i] * 2
	}
	fmt.Println("Нәтиже:", slice)
}
