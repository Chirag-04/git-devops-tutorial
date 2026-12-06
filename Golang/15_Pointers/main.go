package main

import "fmt"

func change_value(num *int) {
	*num = 20
}
func main() {
	val := 10
	fmt.Println("Before update", val)
	change_value(&val)
	fmt.Println("After update", val)
}
