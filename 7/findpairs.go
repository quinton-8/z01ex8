package main

import (
	"fmt"
	"os"
	"strconv"
)

func parseArray(input string) []int {
	result := []int{}
	for _, r := range input {
		if r == '[' || r == ']' || r == ',' || r == ' ' {
			continue
		}
		num, err := strconv.Atoi(string(r))
		if err != nil {
			fmt.Println(err)
			return nil
		}
		result = append(result, num)
	}
	return result
}

func parseTarget(input string) int {
	num, err := strconv.Atoi(input)
	if err != nil {
		return 0
	}
	return num
}

func findPairs(arr []int, n int) [][]int {
	pairs := [][]int{}
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i]+arr[j] == n {
				pairs = append(pairs, []int{i, j})
			}
		}
	}
	return pairs
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Invalid input.")
		return
	}

	arrStr := os.Args[1]
	targetStr := os.Args[2]

	arr := parseArray(arrStr)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }
	target := parseTarget(targetStr)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }

	pairs := findPairs(arr, target)
	if len(pairs) == 0 {
		fmt.Println("No pairs found.")
		return
	}
	fmt.Printf("Pairs with sum %d: %v\n", target, pairs)
}
