package main

import "fmt"

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false 
		}
	}
	return true
}

func main() {
	numbers := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11}

	var prime []int 
	var composites []int

	for _, n := range numbers {
		if isPrime(n) {
			primes = append(primes, n)
		} else if n > 1{
			composites = append(composites, n)
		}
	}

	fmt.Println("Zhai sandar:" primes)
	fmt.Println("Kurama sandar:", composites)

}
