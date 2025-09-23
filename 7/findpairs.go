package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Invalid input.")
		return
	}

	arrStr := os.Args[1]
	targetStr := os.Args[2]

	if !strings.HasPrefix(arrStr, "[") || !strings.HasSuffix(arrStr, "]") {
		fmt.Println("Invalid input.")
		return
	}

	content := strings.TrimSpace(arrStr[1 : len(arrStr)-1])
	if len(content) == 0 {
		fmt.Println("Invalid input.")
		return
	}

	parts := strings.Split(content, ",")
	arr := []int{}
	for _, p := range parts {
		p = strings.TrimSpace(p)

		num, err := strconv.Atoi(p)
		if err != nil {
			fmt.Printf("Invalid number: %s\n", p)
			return
		}
		arr = append(arr, num)
	}

	targetStr = strings.TrimSpace(targetStr)
	if strings.Contains(targetStr, " ") {
		fmt.Println("Invalid target sum.")
		return
	}

	target, err := strconv.Atoi(targetStr)
	if err != nil {
		fmt.Println("Invalid target sum.")
		return
	}

	pairs := [][]int{}
	n := len(arr)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if arr[i]+arr[j] == target {
				pairs = append(pairs, []int{i, j})
			}
		}
	}

	if len(pairs) == 0 {
		fmt.Println("No pairs found.")
		return
	}
	fmt.Printf("Pairs with sum %d: %v\n", target, pairs)
}
