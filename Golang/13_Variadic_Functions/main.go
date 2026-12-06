package main

import "fmt"

func sum(a int, b int) int {
	sum := a + b
	return sum
}

// example function to accept n arguments of a single type

func sum_variadic(nums ...int) int {
	// nums : slice
	total_sum := 0
	for _, num := range nums {
		total_sum = total_sum + num
	}
	return total_sum
}

// example function to accept n arguments of a different type
func variable_variadic(nums ...interface{}) bool {
	for _, num := range nums {
		fmt.Println(num)
	}
	return true
}

func main() {
	fmt.Println("<-- Variadic Functions is Golang -->")
	fmt.Println(sum(2, 3))
	fmt.Println(sum_variadic(1, 2, 3, 4, 5, 6, 7, 8))
	variable_variadic(1, "golang", true)
	numbers := []int{3, 5, 8}
	fmt.Println(sum_variadic(numbers...))
}
