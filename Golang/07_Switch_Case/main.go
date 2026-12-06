package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("<----switch case in golang----->")
	//  Simple Switch case example to check if a number is either 1,2,3 or other
	i := 2
	switch i {
	case 1:
		fmt.Println("value is one")
	case 2:
		fmt.Println("value is two")
	case 3:
		fmt.Println("value is three")
	default:
		fmt.Println("other")
	}

	// multi condition switch case example to check if time.Now().Weekday() is a weekday or a weekend
	current_day := time.Now().Weekday()
	switch current_day {
	case time.Saturday, time.Sunday:
		fmt.Println("Weekend")
	default:
		fmt.Println("weekday")
	}

	// type switch
	var data_type any = 13.435 // other data type
	// car data_type any = 23 // it's an integer
	switch data_type.(type) {
	case int:
		fmt.Println("it's an integer")
	case string:
		fmt.Println("it's a string")
	case bool:
		fmt.Println("it's a boolean")
	default:
		fmt.Println("other data type")
	}

}
