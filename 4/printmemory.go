package main

import "github.com/01-edu/z01"

func PrintMemory(arr [10]byte) {
	hexDigits := "0123456789abcdef"

	for i := 0; i < len(arr); i++ {
		z01.PrintRune(rune(hexDigits[arr[i]>>4]))
		z01.PrintRune(rune(hexDigits[arr[i]&0x0F]))

		if (i+1)%4 == 0 || i == len(arr)-1 {
			z01.PrintRune('\n')
		} else {
			z01.PrintRune(' ')
		}
	}

	for _, r := range arr {
		if r < ' ' || r > '~' {
			z01.PrintRune('.')
		} else {
			z01.PrintRune(rune(r))
		}
	}
	z01.PrintRune('\n')
}

func main() {
	PrintMemory([10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'})
}
