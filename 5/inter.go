package main

import "os"

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	seen := make(map[rune]bool)
	for _, r := range s2 {
		seen[r] = true
	}
	for _, r := range s1 {
		if seen[r] {
			os.Stdout.WriteString(string(r))
			seen[r] = false
		}
	}
	os.Stdout.WriteString("\n")
}
