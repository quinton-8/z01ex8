package main

import (
	"fmt"
)

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}

	if nb%2 == 0 {
		nb++
	}
	for {
		isPrime := true
		for j := 3; j*j <= nb; j += 2 {
			if nb%j == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			return nb
		}
		nb += 2
	}
}

func main() {
	fmt.Println(FindNextPrime(5))
	fmt.Println(FindNextPrime(4))
}
