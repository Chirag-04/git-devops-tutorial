package main

import "fmt"

func main6() {
	x := 10 // x = 10

	f := func() {
		fmt.Println(x) // this line trying to access the variable outside this function scope
		// also this function only defined not being called
	}

	x = 20 // value updated x becomes 20

	f() // now the function is being called accessing the variable x with scope from 5-16
	// o/p should be 20

	y := 10 // y =10

	f2 := func() int {
		y++
		return y
	}

	fmt.Println(f2()) // calling the function and inside that using the variable in its scope so it would be able to access it
	// y becomes 11 and 11 gets printed
	fmt.Println(f2()) // 12
	fmt.Println(f2()) // 13
}
