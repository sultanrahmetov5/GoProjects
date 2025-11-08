package main

import (
	"fmt"
)

func main() {
	arr := []int{1, 2, 3, 4, 5}

	fmt.Println("Bastapqy massiv:", arr)
	first := arr[0]
	arr = arr[1:]
	arr = append(arr, first)
	fmt.Println("Zhylzhygannan kein:", arr)

}
