package main

import "fmt"

// default values of data type (when not declared)
// integer = 0, string = " ",  bool = "false" [ zeroed values]
func main() {
	fmt.Println("<----Arrays Tut ---->")
	var nums [3]int
	fmt.Println(nums[0])
	fmt.Println(nums)
	nums[0] = 3
	nums[1] = 7
	nums[2] = 13
	fmt.Println(nums)

	// another way for print
	array_length := len(nums)
	for i := 0; i < array_length; i++ {
		fmt.Println(nums[i])
	}

	// initialization and declaration of variable
	arr := [3]int{2, 13, 8}
	fmt.Println(arr)

	// 2d arrays in golang
	grid := [2][3]int{{1, 4, 7}, {5, 9, 11}}
	fmt.Println(grid)
}
