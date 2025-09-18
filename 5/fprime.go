package main

import (
	"os"
	"strconv"
	"fmt"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	nb, err := strconv.Atoi(os.Args[1])
    if err != nil {
		return
	}

	result := []int{}
	div := 2
	for nb > 1 {
		for nb%div == 0 {
			result = append(result, div)
			nb /= div
		}
		div++
	}

	for i, v := range result {
		if i > 0 {
			fmt.Print("*")
		}
		fmt.Print(v)
	}
	fmt.Println()
}
