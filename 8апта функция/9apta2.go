package main

import "fmt"

// Көлік туралы құрылым
type Car struct {
	Brand        string // Марка автомобиля
	Manufacturer string // Производитель
	Type         string // Тип
	Year         int    // Год выпуска
	RegDate      int    // Год регистрации
}

func main() {
	// Көліктер тізімі
	cars := []Car{
		{"Toyota", "Japan", "Sedan", 2005, 2006},
		{"Toyota", "Japan", "SUV", 2009, 2009},
		{"BMW", "Germany", "Coupe", 2004, 2005},
		{"Toyota", "Japan", "Hatchback", 2003, 2004},
		{"Honda", "Japan", "Sedan", 2006, 2007},
	}

	fmt.Println("2007 жылға дейін тіркелген Toyota көліктері:\n")

	count := 0
	for _, car := range cars {
		if car.Brand == "Toyota" && car.RegDate < 2007 {
			fmt.Printf("Марка: %s\nӨндіруші: %s\nТип: %s\nШығарылған жыл: %d\nТіркелген жыл: %d\n\n",
				car.Brand, car.Manufacturer, car.Type, car.Year, car.RegDate)
			count++
		}
	}

	if count == 0 {
		fmt.Println("Мұндай көліктер табылған жоқ.")
	} else {
		fmt.Printf("Барлығы %d көлік табылды.\n", count)
	}
}
