package main

import (
	"fmt"
	"maps"
)

// Maps in Go (Golang) are built-in data structures that store key-value pairs. They provide fast lookups, additions, and deletions based on keys.

func main() {
	fmt.Println("Maps in Golang")

	// declaring a map using map literal
	salaries := map[string]int{
		"Alice": 40000,
		"Bob":   50000,
	}
	fmt.Println("Salary of alice is :", salaries["Alice"]) // 40000
	fmt.Println("Salary of bob is :", salaries["Bob"])     // 50000

	// declaring a map using make function
	department := make(map[string]string)
	department["Alice"] = "tech"
	department["Bob"] = "Finance"
	department["Joe"] = "Product"
	fmt.Println("Department of Joe is :", department["Joe"])   // Product
	fmt.Println("Department of elly is :", department["Elly"]) // zero value

	// Functions
	fmt.Println("Length of map department is :", len(department))

	// Deletion of a key in a map
	delete(department, "Bob")
	fmt.Println("Updated Department :", department)
	// clear(department) // use to empty the map

	// Getting a key value pair from map
	// When you look up a key in a map, Go can return two values: the value associated with the key (if it exists) and a boolean flag indicating whether the key was actually found.
	val, isPresent := department["Alice"]
	if isPresent {
		fmt.Println("key present with value =>", val)
	} else {
		fmt.Println("key does not exist in map")
	}
	// we can also use a blank identifier
	// If you only care if the key exists and don't need the actual value, you can ignore the value variable using an underscore (_):
	// _, exists := ages["Bob"]

	// maps package (same as slices package in slice)
	m1 := map[string]int{
		"Price": 10,
		"Qty":   5,
	}

	m2 := map[string]int{
		"Price": 10,
		"Qty":   5,
	}

	fmt.Println(maps.Equal(m1, m2)) // true
}
