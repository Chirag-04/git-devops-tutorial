package main

import "fmt"

func counter() func() int {

	x := 0

	return func() int {
		x++
		return x
	}
}

func main() {

	c1 := counter()
	c2 := counter()

	fmt.Println(c1()) // x= 0 -> calling the fn -> x =1 -> 1 gets printed
	fmt.Println(c1()) // x= 1 -> calling the fn -> x =2 -> 2 gets printed
	fmt.Println(c2()) // x= 0 -> calling the fn -> x =1 -> 1 gets printed
	fmt.Println(c1()) // x= 2 -> calling the fn -> x =3 -> 3 gets printed
	fmt.Println(c2()) // x= 1 -> calling the fn -> x =2 -> 2 gets printed
}
