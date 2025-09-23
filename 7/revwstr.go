package main

import (
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	arg := os.Args[1]

	words := []string{}
	word := ""
	for _, r := range arg {
		if r == ' ' && word != "" {
			words = append(words, word)
			word = ""
		} else {
			word += string(r)
		}
	}
	if word != "" {
		words = append(words, word)
	}

	result := make([]string, len(words))

	for i := range words {
		result[i] = words[len(words)-1-i]
	}

	for i, r := range result {
		if i > 0 {
			os.Stdout.WriteString(" " + r)
		} else {
			os.Stdout.WriteString(r)
		}
	}
	os.Stdout.WriteString("\n")
}
