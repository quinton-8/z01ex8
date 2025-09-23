package main

import (
	"fmt"

	"github.com/01-edu/z01"
)

func WordFlip(str string) string {
	if str == "" {
		return "Invalid Output"
	}

	words := []string{}
	word := ""
	for _, r := range str {
		if r == ' ' && word != "" {
			words = append(words, word)
			word = ""
		} else if r != ' ' {
			word += string(r)
		}
	}
	if word != "" {
		words = append(words, word)
	}

	result := make([]string, len(words))
	for _, r := range words {
		result[i] = words[len(words)-1-i]
	}
	for i, r := range result {
		if i > 0 {
			z01.PrintRune(' ')
			z01.PrintRune(r)
		} else {
			z01.PrintRune(r)
		}
	}
}

func main() {
	fmt.Print(piscine.WordFlip("First second last"))
	fmt.Print(piscine.WordFlip(""))
	fmt.Print(piscine.WordFlip("     "))
	fmt.Print(piscine.WordFlip(" hello  all  of  you! "))
}
