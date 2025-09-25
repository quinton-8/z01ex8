package main

import "os"

func main() {
	if len(os.Args) != 2 {
		os.Stdout.WriteString("\n")
		return
	}

	arg := os.Args[1]
	words := []string{}
	word := ""
	for _, r := range arg {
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
	for i := 0; i < len(words)-1; i++ {
		if i == 0 {
			result[len(words)-1] = words[i]
			result[i] = words[i+1]
		} else {
			result[i] = words[i+1]
		}
	}

	for i, r := range result {
		if i > 0 {
			os.Stdout.WriteString(" " + r)
			continue
		} else {
			os.Stdout.WriteString(r)
		}
	}
	os.Stdout.WriteString("\n")
}
