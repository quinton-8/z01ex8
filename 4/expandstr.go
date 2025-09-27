package main

import (
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	input := os.Args[1]
	words := []string{}
	word := ""

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if ch == ' ' || ch == '\t' {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(ch)
		}
	}
	if word != "" {
		words = append(words, word)
	}

	if len(words) == 0 {
		return
	}
	for i, w := range words {
		if i > 0 {
			os.Stdout.WriteString("   ")
		}
		os.Stdout.WriteString(w)
	}
	os.Stdout.WriteString("\n")
}
