// package main

// import "fmt"

// func operation(a int, b int, f func(int, int) int) int {
// 	// a -> 10 [ 10 passes as value to a]
// 	// b -> 5 [ 5 passes as value to b]
// 	// f -> {return a * b} [ recieved this]
// 	// so f(a,b) means executing {return a * b} with a = 10 and b= 5
// 	return f(a, b)
// }

// func main() {

// 	add := func(a int, b int) int {
// 		return a + b
// 	}

// 	fmt.Println(add(10, 20)) // 30

// 	result := operation(10, 5, func(a int, b int) int { return a * b })

// 	fmt.Println(result) // 50
// }
