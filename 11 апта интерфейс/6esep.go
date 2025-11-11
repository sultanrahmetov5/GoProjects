package main

import (
	"fmt"
	"strconv"
)

func main() {
	var input string
	fmt.Scan(&input) // string ретінде оқимыз

	var x interface{}

	// int немесе float-қа айналдырамыз
	if i, err := strconv.Atoi(input); err == nil {
		x = i
	} else if f, err := strconv.ParseFloat(input, 64); err == nil {
		x = f
	} else {
		x = input
	}

	// Тек “int”, “float”, “string” деп шығару
	switch x.(type) {
	case int:
		fmt.Println("int")
	case float64:
		fmt.Println("float")
	case string:
		fmt.Println("string")
	}
}
