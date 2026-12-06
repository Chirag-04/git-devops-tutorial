package main

// Que1 What is the output

func add(a int, b int) int {
	return a + b
}

// Que2 What is the output?
func change(y int) {
	y = 100
}

// Que3 Will this code compile?
func addition(a int, b int) int {
	a + b
}

// The above will not compile as in the definition we have written that it will return an integer value but we are not returning anything now

// Ques 4 Write a function
func isEven(x int) bool {
	if x%2 == 0 {
		return true
	} else {
		return false
	}
}
