package main

// Que 5 What is the output
func calculate(a int, b int) (int, int) {
	return a + b, a * b // 8, 15
}

// Que 6 Implement this func
func minMax(a int, b int) (int, int) {
	lowest := min(a, b)
	highest := max(a, b)
	return lowest, highest
}

// Ques 7  What happens here?
func test() (int, int) {
	return 10
}

// this should give an error as this test function is expecting to return (int,int) but currently return a single integer

// it should return {minimum, maximum}
