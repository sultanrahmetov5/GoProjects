package main

import "fmt"

func main() {
	// Бірінші тілiм
	slice1 := []int{1, 2, 3}

	// Екінші тілiм
	slice2 := []int{4, 5, 6}

	// slice2-ні slice1-ге қосамыз
	slice1 = append(slice1, slice2...)

	fmt.Println("Нәтиже:", slice1)
}
