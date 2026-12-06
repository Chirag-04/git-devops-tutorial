package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("Slices in golang")
	// slices are dynamic
	// most used construct in golang

	// uninitialized slice is nill (NULL in other language)
	var nums []int
	fmt.Println(nums == nil) // true
	fmt.Println(len(nums))   // 0

	// make() is used to create and initialize slices, maps, and channels.
	numbers := make([]int, 2, 5) // []int = type of slice and 2 = initial length of slice and 5 is the capacity

	// if we will try to add more elements that capacity
	// then capacity will increased to twice (not compulsary)

	// capacity full → allocate larger backing array → copy/move existing elements → append new element → old array eventually becomes garbage (in Go).

	// Go will allocate a larger backing array when the current capacity isn't enough, but it is not necessarily 2× the old capacity.
	fmt.Println("Initial slice : ", numbers) // [0 0]

	fmt.Println("Initial capacity of slice :  ", cap(numbers)) // 5
	numbers = append(numbers, 1, 2, 3, 4)

	fmt.Println("Updated slice : ", numbers)                  // [0 0 1 2 3 4]
	fmt.Println("Updated capacity of slice : ", cap(numbers)) // 10

	// another way of creating a slice : numbers := []int{} (empty slice)

	// Also we can use indices to insert an element
	numbers[0] = 101
	numbers[1] = 201

	fmt.Println(numbers)

	var nums2 = make([]int, len(numbers))
	fmt.Println("Before copying", numbers, nums2)
	copy(nums2, numbers)
	fmt.Println("After copying", numbers, nums2)

	// slice operators
	var arr = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(arr[0:4]) // start from index 0 and ends at index 4
	fmt.Println(arr[2:4]) // [3 4]
	fmt.Println(arr[:4])  // [1 2 3 4]

	// slices package
	var arr1 = []int{1, 2, 3}
	var arr2 = []int{1, 2, 3}
	fmt.Println(slices.Equal(arr1, arr2)) // true

	// 2D slices
	var grid = [][]int{{1, 2}, {3, 4}, {6, 7}}
	fmt.Println(grid) // [[1 2] [3 4] [6 7]]

}
