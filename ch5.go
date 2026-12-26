package main

import "fmt"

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
//
// func add(i int, j int) (int, error) { return i + j, nil }
// func sub(i int, j int) (int, error) { return i - j, nil }
// func mul(i int, j int) (int, error) { return i * j, nil }
// func div(i int, j int) (int, error) {
// 	if j == 0 {
// 		return 0, errors.New("division by zero error")
// 	}
// 	return i / j, nil
// }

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
	// var calculationInput = "hello"
	// var sliceOfSymbols = []string{"+", "-", "*", "/"}
	//
	// var opMap = map[string]func(int, int) (int, error){
	// 	"+": add,
	// 	"-": sub,
	// 	"*": mul,
	// 	"/": div,
	// }
	// expressions := [][]string{
	// 	{"2", "+", "3"},
	// 	{"2", "-", "3"},
	// 	{"2", "*", "3"},
	// 	{"2", "/", "3"},
	// 	{"2", "%", "3"},
	// 	{"5", "/", "0"},
	// }
	// for _, expression := range expressions {
	// 	if len(expression) != 3 {
	// 		fmt.Println("invalid expression:", expression)
	// 		continue
	// 	}
	// 	p1, err := strconv.Atoi(expression[0])
	// 	if err != nil {
	// 		fmt.Println(err)
	// 		continue
	// 	}
	// 	op := expression[1]
	// 	opFunc, ok := opMap[op]
	// 	if !ok {
	// 		fmt.Println("unsupported operator:", op)
	// 		continue
	// 	}
	// 	p2, err := strconv.Atoi(expression[2])
	// 	if err != nil {
	// 		fmt.Println(err)
	// 		continue
	// 	}
	// 	result, err := opFunc(p1, p2)
	// 	if err != nil {
	//
	// 		fmt.Println("Error processing:", err)
	// 		return
	// 	}
	//
	// 	fmt.Println(result)
	// }
	// 	data, err := fileLen("./ch1.txt")
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	fmt.Println(data)
	helloPrefixer := prefixer("Hello ")

	fmt.Println(helloPrefixer("Bob"))
	fmt.Println(helloPrefixer("Damian"))
	fmt.Println(helloPrefixer("Helen"))
}

func prefixer(input string) func(string) string {

	return func(s string) string {
		return input + s
	}
}

//
// func fileLen(name string) (int, error) {
// 	file, err := os.Open(name)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()
//
// 	var returnData int
//
// 	data := make([]byte, 2048)
// 	for {
// 		count, err := file.Read(data)
// 		if err != nil {
// 			if err != io.EOF {
// 				log.Fatal(err)
// 				return 0, errors.New("Error counting bytes")
// 			}
// 			break
// 		}
//
// 		returnData, err = os.Stdout.Write(data[:count])
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 	}
// 	return returnData, nil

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
