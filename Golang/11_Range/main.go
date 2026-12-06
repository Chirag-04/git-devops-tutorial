package main

import "fmt"

func main() {
	fmt.Println("< - - - Range in Golang - - - >")

	// Iterating using for loop
	nums := []int{1, 3, 5, 6, 4, 3, 8, 7}
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}
	// Iterating using range [ array /slice]
	for idx, num := range nums {
		fmt.Println(idx, num)
	}
	// Iterating using range [ map ]
	roll_no := map[string]int{
		"Alice":     11,
		"Bob ":      20,
		"Catherine": 55,
	}
	for k, v := range roll_no {
		fmt.Println(k, v)
	}
	// Iterating using range [ string ]
	// range over a string iterates over Unicode code points (called runes in Go), not single-character strings.

	// In Go, a rune is an alias for int32. When you print ch directly with fmt.Println, it prints the numerical Unicode ASCII/UTF-8 value of that character (e.g., 103 for 'g').

	// The idx returned when using range on a string is the byte index where the character starts

	// 	Because Go strings are stored as UTF-8 encoded bytes:

	// Standard ASCII characters (like 'a', 'b', '1') take 1 byte. For these, the byte index matches the character index (0, 1, 2, 3...).

	// Non-ASCII characters (like 'é', '', '🚀') take 2 to 4 bytes. When range encounters one, the index jumps forward by the number of bytes that character uses!
	for idx, ch := range "golang" {
		// fmt.Println(idx, ch)
		fmt.Println(idx, string(ch))

	}

	for idx, ch := range "go🚀lang" {
		fmt.Println(idx, string(ch))
	}
	// output
	// 0 g
	// 1 o
	// 2 🚀
	// 6 l
	// 7 a
	// 8 n
	// 9 g

	// understanding the output

	// 0 103  // 103 is ASCII/Unicode for 'g'
	// 1 111  // 111 is ASCII/Unicode for 'o'
	// 2 108  // 108 is ASCII/Unicode for 'l'
	// ...

	//The idx returned when using range on a string is the byte index where the character starts

}
