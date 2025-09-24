package main

import (
	"fmt"
)

func ItoaBase(value, base int) string {
	if value == 0 {
		return "0"
	}

	digits := "0123456789ABCDEF"
	negative := value < 0
	if negative {
		value = -value
	}

	res := ""
	for value > 0 {
		remainder := value % base
		res = string(digits[remainder]) + res
		value /= base
	}

	if negative {
		res = "-" + res
	}
	return res
}

func main() {
	fmt.Println(ItoaBase(10, 2))
	fmt.Println(ItoaBase(255, 16))
	fmt.Println(ItoaBase(-42, 4))
	fmt.Println(ItoaBase(123, 10))
	fmt.Println(ItoaBase(0, 8))
	fmt.Println(ItoaBase(255, 2))
	fmt.Println(ItoaBase(-255, 16))
	fmt.Println(ItoaBase(15, 16))
	fmt.Println(ItoaBase(10, 4))
	fmt.Println(ItoaBase(255, 10))
}
