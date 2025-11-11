package main

import "fmt"

func main() {
	var v interface{}
	fmt.Scan(&v)
	switch v.(type) {
	case int:
		fmt.Println("int")
	case string:
		fmt.Println("string")
	case float64:
		fmt.Println("float")
	default:
		fmt.Println("басқа тип")
	}
}
