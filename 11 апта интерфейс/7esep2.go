package main

import "fmt"

type Payment interface {
	Pay()
}

type CardPayment struct{}
type CashPayment struct{}

func (c CardPayment) Pay() {
	fmt.Println("Төлем картамен")
}

func (c CashPayment) Pay() {
	fmt.Println("Төлем қолма-қол")
}

func main() {
	var p Payment

	p = CardPayment{}
	p.Pay()

	p = CashPayment{}
	p.Pay()
}
