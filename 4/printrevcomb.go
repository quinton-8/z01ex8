package main

import "fmt"

func main() {
	first := true
	for a := 9; a >= 0; a-- {
		for b := a - 1; b >= 0; b-- {
			for c := b - 1; c >= 0; c-- {
				if !first {
					fmt.Print(", ")
				}
				str := string(rune('0'+a)) + string(rune('0'+b)) + string(rune('0'+c))
				fmt.Print(str)
				first = false
			}
		}
	}
	fmt.Println()
}
