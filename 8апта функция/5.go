package main

import (
	"errors"
	"fmt"
	"strconv"
)

// 1. Деректерді оқу (мысалы, файлдан немесе енгізуден)
func ReadData() (string, error) {
	var input string
	fmt.Print("Мәлімет енгізіңіз (мысалы: 42): ")
	fmt.Scan(&input)

	if input == "" {
		return "", errors.New("деректер бос")
	}
	return input, nil
}

// 2. Мәліметті талдау (парсинг)
func ParseData(data string) (int, error) {
	number, err := strconv.Atoi(data)
	if err != nil {
		return 0, fmt.Errorf(" парсинг қатесі: %v", err)
	}
	return number, nil
}

// 3. Логика орындау (мысалы, санның квадратын табу)
func ProcessData(n int) (int, error) {
	if n < 0 {
		return 0, errors.New(" теріс санмен жұмыс жасауға болмайды")
	}
	return n * n, nil
}

func main() {
	// 1-қадам: деректерді оқу
	data, err := ReadData()
	if err != nil {
		fmt.Println("Қате:", err)
		return
	}

	// 2-қадам: парсинг
	num, err := ParseData(data)
	if err != nil {
		fmt.Println("Қате:", err)
		return
	}

	// 3-қадам: логика орындау
	result, err := ProcessData(num)
	if err != nil {
		fmt.Println("Қате:", err)
		return
	}

	// Егер бәрі сәтті болса
	fmt.Printf("Нәтиже: %d² = %d\n", num, result)
}
