package main

import "fmt"

// Интерфейс
type MathOperation interface {
	Compute(a, b float64) float64
}

// Struct-тар
type Add struct{}

func (Add) Compute(a, b float64) float64 { return a + b }

type Sub struct{}

func (Sub) Compute(a, b float64) float64 { return a - b }

type Mul struct{}

func (Mul) Compute(a, b float64) float64 { return a * b }

type Div struct{}

func (Div) Compute(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Ошибка: деление на ноль")
		return 0
	}
	return a / b
}

func main() {
	var a, b float64
	var op string

	fmt.Print("Сандарды енгізіңіз: ")
	fmt.Scan(&a, &b)
	fmt.Print("Операцияны енгізіңіз (+, -, *, /): ")
	fmt.Scan(&op)

	var operation MathOperation

	switch op {
	case "+":
		operation = Add{}
	case "-":
		operation = Sub{}
	case "*":
		operation = Mul{}
	case "/":
		operation = Div{}
	default:
		fmt.Println("Белгісіз операция")
		return
	}

	result := operation.Compute(a, b)
	fmt.Println("Нәтиже:", result)
}
