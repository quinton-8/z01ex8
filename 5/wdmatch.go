package main

import "os"

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	j := 0
	for i := 0; i < len(s1); i++ {
		for j < len(s2) {
			if s1[i] == s2[j] {
				j++
				break
			}
			if j == len(s2)-1 && s1[i] != s2[j] {
				return
			}
			j++
		}
	}
	os.Stdout.WriteString(s1 + "\n")
}
