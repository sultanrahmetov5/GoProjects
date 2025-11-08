package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Мен Go тілін жақсы көремін. Go өте ыңғайлы тіл!"

	// "Go" деген сөзді "Python" сөзіне ауыстырамыз
	newText := strings.ReplaceAll(text, "Go", "с++")

	fmt.Println(newText)
}
