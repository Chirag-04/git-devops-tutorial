package main

import "fmt"

var day string = "Sunday" // declared and not used
// date := 16 (Note: := can only be used inside functions, not at the package level).
func main() {

	// Declaration of variable

	// explicitly mentioning the type
	var name string = "chirag"
	var age int = 90
	fmt.Println(name)
	fmt.Println(age)

	// without mentioning the type
	var isRaining = false // Inferred as boolean
	fmt.Println(isRaining)

	// using short variables declaration
	width := 18.99 // Inferred as float
	fmt.Println(width)

	// declaration but not initializing a variable
	var car_name string
	car_name = "mustang"
	fmt.Println(car_name)

	// var bike_name
	// bike_name = "duke"
	var bike_name = "duke"
	fmt.Println(bike_name)

	const Pi = 3.14
	fmt.Println(Pi)

	var (
		host = "localhost"
		port = 8080
	)

	fmt.Println(host)
	fmt.Println(port)
}
