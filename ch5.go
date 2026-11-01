package main

import (
	"errors"
	"fmt"
)

// func addNums(n ...int) []int {
//
//		output := make([]int, 0, len(n))
//		output = append(output, n...)
//
//		return output
//	}
func divAndRem(num, denum int) (int, int, error) {
	if denum == 0 {
		return 0, 0, errors.New("cannot divide by zero")
	}
	return num / denum, num % denum, nil
}

func main() {
	// Variable parameters
	// fmt.Println(addNums([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}...))
	result, rem, err := divAndRem(6, 2)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(result, rem)

}

// NOTES
// Golang  doesn't support named and optional parameters.
// If they want to be emulated, a struct with fields to match the desired parameters is defined and passed into the function

// Go supports variadic parameters, which allows a slice of a specified type to be created by passing in any number of values through the func. it is denoted by three dots

// Go allows for multiple return values from funcs
