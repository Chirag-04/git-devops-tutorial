package main

import "fmt"

func main() {
	fmt.Println("if-else in golang")

	// if else
	age := 12
	if age > 18 {
		fmt.Println("Person is an adult")
	} else {
		fmt.Println("Person is not an adult")
	}

	println(" = = = = = = = = ==")
	// else if
	if age > 18 {
		fmt.Println("Person is an adult")
	} else if age > 12 {
		fmt.Println("Person is a teenager ")
	} else {
		fmt.Println("Person is a kid")
	}
	println(" = = = = = = = = ==")
	// if else with logical operators
	isDevops := true
	role := "admin"
	if role == "admin" && isDevops == true {
		fmt.Println("Person is a devops guy and has admin permission")
	} else if isDevops == true && role != "admin" {
		fmt.Println("Person is a devops guy but does not have admin permission")
	} else {
		fmt.Println("Person is a dev")
	}
	println(" = = = = = = = = ==")
	// declaration of variable inside the if-else
	if id := 10; id > 10 {
		fmt.Println("Id is greater than 10")
	} else {
		fmt.Println("ID is smaller than 10")
	}
	// go does not have ternary operator we have to use if-else condition to achieve that

}
