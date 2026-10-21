package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello world!")

}

// NOTES
// Golang  doesn't support named and optional parameters.
// If they want to be emulated, a struct with fields to match the desired parameters is defined and passed into the function

// Go supports variadic parameters, which allows a slice of a specified type to be created by passing in any number of values through the func. it is denoted by three dots
