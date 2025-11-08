package main

import (
	"fmt"
	"sort"
)

// Туған күн құрылымы
type Date struct {
	Year  int
	Month int
	Day   int
}

// NOTE құрылымы
type Note struct {
	Name  string
	Tele  string
	Birth Date
}

func main() {
	var blocknote []Note

	// 10 адамның мәліметін енгізу
	for i := 0; i < 10; i++ {
		var n Note
		fmt.Printf("\n%d-адамның мәліметін енгіз:\n", i+1)
		fmt.Print("Аты-жөні: ")
		fmt.Scan(&n.Name)
		fmt.Print("Телефон: ")
		fmt.Scan(&n.Tele)
		fmt.Print("Туған жылы, айы, күні (мысалы: 1999 12 25): ")
		fmt.Scan(&n.Birth.Year, &n.Birth.Month, &n.Birth.Day)

		blocknote = append(blocknote, n)
	}

	//Сұрыптау туған күні бойынша (өсу ретімен)
	sort.Slice(blocknote, func(i, j int) bool {
		if blocknote[i].Birth.Year != blocknote[j].Birth.Year {
			return blocknote[i].Birth.Year < blocknote[j].Birth.Year
		}
		if blocknote[i].Birth.Month != blocknote[j].Birth.Month {
			return blocknote[i].Birth.Month < blocknote[j].Birth.Month
		}
		return blocknote[i].Birth.Day < blocknote[j].Birth.Day
	})

	//Нәтижені шығару
	fmt.Println("\nТуған күні бойынша сұрыпталған тізім:")
	for _, n := range blocknote {
		fmt.Printf("%-15s Телефон: %-10s Туған күні: %02d.%02d.%d\n",
			n.Name, n.Tele, n.Birth.Day, n.Birth.Month, n.Birth.Year)
	}
}
