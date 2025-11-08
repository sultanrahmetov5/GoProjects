package main

import (
    "fmt"
    "github.com/dustin/go-humanize"
)

func main() {
    fmt.Println("Файл көлемі:", humanize.Bytes(5242880)) // 5 MB
}
