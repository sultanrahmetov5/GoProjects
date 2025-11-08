package main

import (
    "fmt"
    "github.com/goccy/go-json"
)

type Student struct {
    Name string
    Age  int
}

func main() {
    s := Student{"Айдана", 20}
    data, _ := json.Marshal(s)
    fmt.Println(string(data))
}
