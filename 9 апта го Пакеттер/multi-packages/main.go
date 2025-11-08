package main

import (
	"fmt"
	"multi-packages/calc"
	"multi-packages/stringutils"
)

func main() {
	text := "GoLang"
	number := 5

	reversed := stringutils.Reverse(text)
	squared := calc.Square(number)

	fmt.Println("Бастапқы мәтін:", text)
	fmt.Println("Теріс айналған мәтін:", reversed)
	fmt.Println("Сан:", number)
	fmt.Println("Квадрат:", squared)
}
