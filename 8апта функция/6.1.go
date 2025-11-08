package main

import "fmt"

// Университет туралы құрылым
type University struct {
	Name string
	City string
}

// Студент туралы құрылым
type Student struct {
	Name string
	Age  int
	Uni  *University // Көрсеткіш өріс (pointer to another struct)
}

func main() {
	// Университет объектісін жасау
	u1 := University{
		Name: "Әл-Фараби атындағы ҚазҰУ",
		City: "Алматы",
	}

	// Студент объектісі, университетке көрсеткішпен байланысқан
	s1 := Student{
		Name: "Алия",
		Age:  20,
		Uni:  &u1, // Көрсеткіш беру
	}

	// Нәтижені шығару
	fmt.Println("Студент аты:", s1.Name)
	fmt.Println("Жасы:", s1.Age)
	fmt.Println("Оқитын университет:", s1.Uni.Name)
	fmt.Println("Қала:", s1.Uni.City)

	// Көрсеткіш арқылы университет атын өзгерту
	s1.Uni.Name = "Л.Н. Гумилев атындағы ЕҰУ"

	fmt.Println("\nӨзгерткеннен кейін:")
	fmt.Println("Оқитын университет:", s1.Uni.Name)
}
