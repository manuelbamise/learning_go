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
