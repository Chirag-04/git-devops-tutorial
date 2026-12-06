package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func user_details(name string) (int, string, bool) {
	age := 23
	nationality := "indian"
	isEligible := true

	return age, nationality, isEligible
}

// Callback
func apply_operation(a int, b int, op func(int, int) int) int {
	return op(a, b)
}

// Closure
func getAddFun() func(int, int) int {
	add_fun := func(a int, b int) int {
		return a + b
	}
	return add_fun
}

func main() {
	fmt.Println("<== Functions in Golang ==>s")

	// functions syntax

	// func function_name(variable_name variable_type) return_variable_type {
	// 	return return_variable
	// }
	// function example [ single return value]
	sum := add(4, 6)
	fmt.Println("Sum of numbers is :", sum)

	// function example [ multi return value ]
	_, nationality, isEligible := user_details("Anthony")
	fmt.Println(nationality, isEligible)

	// in golang the functions are first-class citizens.ie
	// This means functions are treated like any other variable: you can assign them to variables, pass them as arguments to other functions, return them from functions, and store them in data structures (like maps or slices).

	greet := func(name string) string {
		return "Hello" + " " + name
	}

	msg := greet("Alice")
	fmt.Println(msg)

	add_fn := func(a int, b int) int {
		return a + b
	}

	mult_fn := func(a int, b int) int {
		return a * b
	}

	fmt.Println("Applying addition operation", apply_operation(3, 4, add_fn))
	fmt.Println("Applying multiplying operation", apply_operation(3, 4, mult_fn))
}
