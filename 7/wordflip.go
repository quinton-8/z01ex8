package main

import (
	"fmt"
)

func WordFlip(str string) string {
	if str == "" {
		return "Invalid Output\n"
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
	strs := ""
	for i := range words {
		result[i] = words[len(words)-1-i]
	}
	for i, r := range result {
		if i > 0 {
			strs += " " + r
		} else {
			strs += r
		}
	}
	return strs + "\n"
}

func main() {
	fmt.Print(WordFlip("First second last"))
	fmt.Print(WordFlip(""))
	fmt.Print(WordFlip("     "))
	fmt.Print(WordFlip(" hello  all  of  you! "))
}
