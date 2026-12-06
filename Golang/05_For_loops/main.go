package main

import "fmt"

func main() {
	fmt.Println("< - - - Classic For loops in Golang - - - >")

	// class for loop
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
	fmt.Println("< - - - While loops in Golang - - - >")
	// while loop
	j := 2
	for j <= 5 {
		fmt.Println(j)
		j = j + 2
	}
	fmt.Println("< - - - Infinite loop in Golang - - - >")
	// infinite loop
	// k := 1
	// for {
	// 	fmt.Println(k)
	// 	k++
	// }
	fmt.Println("< - - - Continue and Break Keyword in Golang - - - >")
	// continue and break keyword
	// Let say we want to print all number from 1 to 20 excluding multiples of 2
	for k := 1; k <= 20; k++ {
		if k%2 == 0 {
			continue
		}
		fmt.Println(k)
	}
	fmt.Println("< - - - Range Keyword in Golang - - - >")
	// range
	for m := range 5 {
		fmt.Println(m)
	}
}
