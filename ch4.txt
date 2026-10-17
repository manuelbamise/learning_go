package main

import "fmt"

func main() {
	// x := 10
	// if x > 5 {
	// 	fmt.Println(x)
	// 	x := 5
	// 	fmt.Println(x)
	// }
	// fmt.Println(x)
	//
	// if n := rand.Intn(10); n==0{
	// 	fmt.Println("This number is too low")
	// }else if n > 5 {
	// 	fmt.Println("This number is too large: ", n)
	// } else {
	// 	fmt.Println("That's a good number: ", n)
	// }
	//
	// complete C-style for
	// for i := 0;i<10;i++{
	// 	fmt.Println(i)
	// }
	// condition-only for statement
	// i := 1
	// for i < 10{
	// 	fmt.Println(i)
	// 	i = i * 2
	// }
	//
	// infinite for loop
	// for {
	// 	fmt.Println("Hello")
	// 	}
	// newSlice := []int{10,28,22,18,50,39}
	//
	// fmt.Println(newSlice)
	//
	// for _,v := range newSlice {
	// 	fmt.Println(v)
	// // }
	// samples := []string{"Hello", "apple_n!"}
	//
	// outer:
	// 	for _, sample := range samples {
	// 		for i, v := range sample {
	// 			fmt.Println(i, v, string(v))
	// 			if v == 'l' {
	// 				continue outer
	// 			}
	// 		}
	// 	}
	// words := []string{"a", "cow", "smile", "gopher", "octopus", "anthropologist"}
	//
	// for _, word := range words {
	// 	switch size := len(word); size {
	// 	case 1, 2, 3, 4:
	// 		fmt.Println(word, "is a short word")
	// 	case 5:
	// 		fmt.Println(word, "is exactly the right length: ", len(word))
	// 	case 6, 7, 8:
	// 	default:
	// 		fmt.Println(word, "is a long word")
	// 	}
	// }
	//
	// loop:
	// 	for i := range 10 {
	// 		switch i {
	// 		case 0, 2, 4, 6:
	// 			fmt.Println(i, " is even")
	// 		case 3:
	// 			fmt.Println(i, " is divisible by 3 but not 2")
	// 		case 7:
	// 			fmt.Println("exit loop")
	// 			break loop
	// 		default:
	// 			fmt.Println(i, " is boring")
	//
	// 		}
	// 	}
	// words := []string{"hi", "salutations", "hello"}
	// for _, word := range words {
	// 	switch wordlen := len(word); {
	// 	case wordlen < 5:
	// 		fmt.Println(word, "is a short word!")
	// 	case wordlen > 10:
	// 		fmt.Println(word, "is a long word!")
	// 	default:
	// 		fmt.Println(word, "is exactly the right length")
	// 	}
	// }
	//
	// intSlice := []int{}
	//
	// for range 100 {
	// 	newRandomNumber := rand.Intn(100)
	// 	intSlice = append(intSlice, newRandomNumber)
	// }
	//
	// fmt.Println(len(intSlice))
	// fmt.Println(intSlice)
	//
	// for _, num := range intSlice {
	// 	// if num%3 == 0 && num%2 == 0 {
	// 	// 	fmt.Println(num, "Six!")
	// 	// 	continue
	// 	// }
	// 	//
	// 	// if num%3 == 0 {
	// 	// 	fmt.Println(num, "Three!")
	// 	// 	continue
	// 	// }
	// 	//
	// 	// if num%2 == 0 {
	// 	// 	fmt.Println(num, "Two!")
	// 	// 	continue
	// 	// }
	// 	//
	// 	// fmt.Println(num, "Never mind")
	//
	// 	switch {
	// 	case num%3 == 0:
	// 		fmt.Println(num, "Three!")
	// 	case num%2 == 0:
	// 		fmt.Println(num, "Two!")
	// 	case num%3 == 0 && num%2 == 0:
	// 		fmt.Println(num, "Six!")
	// 	default:
	// 		fmt.Println(num, "Never mind")
	//
	// 	}
	//
	// }
	//

	// var total int
	//
	// for i := range 10 {
	// 	total := +i
	// 	fmt.Println(total)
	// }
	//
	fmt.Println("Hello, world!")
}

// NOTES
// Each place where a variable declaration occurs is called a block
// A shadowing variable is a variable that has the same name as a variable in a containing block
// Just tips to be careful when naming things the same as identifiers in the universal block
//
// Parentheses aren't put around the condition in Golang's if statement
//
// FOR is the only looping keyword in Golang. and it is used in four formats.
// complete C-style for
// condition-only for
// infinite for
// for-range
//
// GO has a break keyword to break out of an infinite loop
// for-ranged values are copies of the original.., modifying the variable in the loop will not change the value of the compound type
// there are labels in go used to change the control flow of code
//
// Most of the time, the for-range format will be used
// the bset time to use the complete C-style for loop is when iteration is not starting from the first to last element in the compound type.
//
// A break statement is not needed inside the switch cases to break out a case, it should only be used when  breaking out of a loop with a label
// A blank switch stat doesn't specify the value being compared against. Unlike a regular switch that checks for equality, a blank switch allows boolean comparison for the cases.
// A switch indicates there's a relationship between values or comparisons in each case
// blank switches should be favored over if/else chains
//
// Golang has a goto statement. It's execution is a lot different from others
// the goto statement specifies a labelled line of code and execution jumps to it.
// However, variable declaration can not be jumped over and jumps into innner or parallel blocks are not allowed.
// goto statments should be avoided but there are rare cases where the use of it improves code readability
