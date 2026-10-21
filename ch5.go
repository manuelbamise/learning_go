package main

import (
	"fmt"
)

//
// func addNums(n ...int) []int {
//
// 	output := make([]int, 0, len(n))
// 	output = append(output, n...)
//
// 	return output
// }

func main() {
	// Variable parameters
	// fmt.Println(addNums([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}...))

	fmt.Println("Hello world!")

}

// NOTES
// Golang  doesn't support named and optional parameters.
// If they want to be emulated, a struct with fields to match the desired parameters is defined and passed into the function

// Go supports variadic parameters, which allows a slice of a specified type to be created by passing in any number of values through the func. it is denoted by three dots
