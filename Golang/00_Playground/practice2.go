package main

import "fmt"

// Round 3

// Que8 What is the output?
func main2() {
	x := 10 // x =10

	{
		x = 20 // x =20 (same variable)
	}

	fmt.Println(x) // 20
}

// Que 8
func main3() {
	if true {
		x := 10 // initialization of variable with scope between 20 and 22
	}

	fmt.Println(x) // undeclared variable
}

// This will throw an error

// // Que 7
// func main() {
// 	x := 10 // x = 10

// 	if true {
// 		x := 20        // local variable with scope between line 12 and 15
// 		fmt.Println(x) // 20
// 	}

// 	fmt.Println(x) // 10

// 	main2()
// }
