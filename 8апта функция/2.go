package main

import "fmt"

// Бұл функция — аргумент ретінде басқа функцияны (fn) қабылдайды.
// fn функциясы бір бүтін сан алып, true/false қайтарады.
func CheckEvenOddFunc(fn func(int) bool) {
	var num int
	fmt.Print("Сан енгізіңіз: ")
	fmt.Scan(&num)

	if fn(num) {
		fmt.Println(num, "— жұп сан ✅")
	} else {
		fmt.Println(num, "— тақ сан ❌")
	}
}

// Бұл — негізгі функция, ол санның жұп екенін тексереді
func isEven(n int) bool {
	return n%2 == 0
}

func main() {
	// CheckEvenOddFunc функциясына isEven функциясын параметр ретінде береміз
	CheckEvenOddFunc(isEven)
}
