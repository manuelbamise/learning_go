package main

import (
	"fmt"
)

// func addNums(n ...int) []int {
//
//		output := make([]int, 0, len(n))
//		output = append(output, n...)
//
//		return output
//	}
//
//	func divAndRem(num, denum int) (int, int, error) {
//		if denum == 0 {
//			return 0, 0, errors.New("cannot divide by zero")
//		}
//		return num / denum, num % denum, nil
//	}

func main() {
	// Variable parameters
	// fmt.Println(addNums([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}...))
	// result, rem, err := divAndRem(6, 2)
	// if err != nil {
	// 	fmt.Println(err)
	// }
	//
	// var newVar string
	//
	// func(j string) {
	// 	newVar = j
	// }("This is the anon func being called immediately")
	// fmt.Println(newVar)

	// fmt.Println("Hello, world")
	var calculationInput = "hello"
	var sliceOfSymbols = []string{"+", "-", "*", "/"}

	var leftHandValue string
	var rightHandValue string

	for _, item := range calculationInput {
		itemStr := string(item)
		fmt.Println(itemStr)

		for itemSymbol := range sliceOfSymbols {
			if itemStr == string(itemSymbol) {
				leftHandValue += itemStr
			}

			leftHandValue += itemStr
		}
	}

}

// NOTES
// Golang  doesn't support named and optional parameters.
// If they want to be emulated, a struct with fields to match the desired parameters is defined and passed into the function

// Go supports variadic parameters, which allows a slice of a specified type to be created by passing in any number of values through the func. it is denoted by three dots

// Go allows for multiple return values from funcs
// multiple return values should be assigned to the equivalent variable
// Just like with the for range loops.., values that don't want to be used from a func that returns multiple values can be assigned to an underscore(_)
// All named return values should be enclosed in parantheses.
// Go assigns whatever is returned from a func to the named parameters, even if the parameters have been assigned another value..
// Never use blank returns inside funcs

// Functions can also be passed as values.., the function signature can be used to create a function variable which can  be assigned any function with the same number of parameter and return types
// the zero value for a function variable is nil

// The type keyword can also be used to create a function type
// Instead of writing :
// 	var opMap = map[string] func(int,int)int{}...
// 	we can have a type opFuncType func(int,int)int
// 	then var opMap = map[string] opFuncType{}

// Since package scope variables can be declared, package scope variables that are assigned anonnymous Functions can also be declared

// A closure is a function within a function that can access and modify variables within the outer scope(outer function), even after the outer function has finished executing.
// A closure can also both be passed as a parameter to  and returned from another function

// Go is a call by value language.. i.e when a parameter is provided to a function,Go always makes a copy of the value.
