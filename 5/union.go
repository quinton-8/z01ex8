package main

import (
	"github.com/01-edu/z01"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		z01.PrintRune('\n')
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	seen := make(map[rune]bool)
	for _, r := range s1 {
		if !seen[r] {
			z01.PrintRune(r)
			seen[r] = true
		}
	}
	for _, r := range s2 {
		if !seen[r] {
			z01.PrintRune(r)
			seen[r] = true
		}
	}
	z01.PrintRune('\n')
}
