package main

import "fmt"

// Тауар туралы құрылым (структура)
type Product struct {
	Name         string  // Атауы
	Quantity     int     // Саны
	Price        float64 // Бағасы
	Manufacturer string  // Өндіруші
	Date         string  // Келген күні
}

func main() {
	// Тауарлар тізімі
	products := []Product{
		{"Телефон", 10, 150000, "Samsung", "2025-01-10"},
		{"Ноутбук", 3, 350000, "Lenovo", "2025-02-05"},
		{"Құлаққап", 8, 20000, "Xiaomi", "2025-03-15"},
		{"Теледидар", 4, 220000, "LG", "2025-04-02"},
		{"Тышқан", 7, 8000, "Logitech", "2025-05-12"},
	}

	// Шекті баға (мысалы, 100000 теңгеден жоғары)
	var limit float64
	fmt.Print("Баға шегін енгізіңіз: ")
	fmt.Scan(&limit)

	fmt.Println("\nБағасы", limit, "теңгеден жоғары тауарлар:")
	count := 0
	for _, p := range products {
		if p.Price > limit { // 👉 Бағасы limit-тен жоғары болса
			fmt.Printf("Атауы: %s\nСаны: %d\nБағасы: %.2f\nӨндіруші: %s\nКелген күні: %s\n\n",
				p.Name, p.Quantity, p.Price, p.Manufacturer, p.Date)
			count++
		}
	}

	if count == 0 {
		fmt.Println("Мұндай тауар табылмады.")
	} else {
		fmt.Printf("Барлығы %d тауар табылды.\n", count)
	}
}
