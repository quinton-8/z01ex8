package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// must have exactly 1 argument (besides program name)
	if len(os.Args) != 2 {
		return
	}

	// parse argument
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n <= 0 {
		return
	}

	// print multiplication table
	for i := 1; i <= 9; i++ {
		fmt.Printf("%d x %d = %d\n", i, n, i*n)
	}
}
