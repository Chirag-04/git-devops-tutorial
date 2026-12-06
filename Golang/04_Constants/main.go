package main

import "fmt"

func main() {
	fmt.Println("Constants in Golang")
	const name string = "mike"
	// name = "joe" (not allowd)

	const (
		port     = 5432
		database = "psql"
		username = "admin"
		isSSL    = true
	)
	fmt.Println(port, database, username, isSSL)
}
