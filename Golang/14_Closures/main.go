package main

import "fmt"

func test() {
	fmt.Println("hello golang!!")
}

func test2(x int, myFunc func(int) int) int {
	res := myFunc(x)
	return res
}

func returnFunc(word string) func() {
	return func() { fmt.Println("Hello", word) }
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
func main() {
	test()
	x := test // it's liking passing the reference and not actually calling test function
	// basically assigning a function to a variable
	x()

	greet := func(x int) int {
		x *= -1
		return x
	}
	val := greet(4)
	fmt.Println(val)

	negation := func(x int) int {
		return x * -1
	}(8)

	fmt.Println(negation)
	result := test2(5, greet)
	fmt.Println(result)

	// Immediate fn call
	func() {
		fmt.Println("i am a test fn")
	}()

	returnFunc("chirag")()
	returnFunc("adele")()

	c := counter()
	v1 := c()
	fmt.Println("Updated value of counter :", v1)

	v2 := c()
	fmt.Println("Updated value of counter :", v2)

}
