package main

import "fmt"

type MyError string

func (e MyError) Error() string { return string(e) }

func main() {
	var err error = MyError("қате")
	fmt.Println(err)
}
