package main

import "fmt"

func ConcatSlice(slice1, slice2 []int) []int {
	result := make([]int, len(slice1)+len(slice2))
	for i := 0; i < len(slice1); i++ {
		result[i] = slice1[i]
	}
	for j := 0; j < len(slice2); j++ {
		result[len(slice1)+j] = slice2[j]
	}
	return result
}

func main() {
	fmt.Println(ConcatSlice([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(ConcatSlice([]int{}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(ConcatSlice([]int{1, 2, 3}, []int{}))
}
