//Basic Calculator

package main

import (
	"fmt"
)

func main() {

	//VARIABLE DECLARATION

	intOne := 15
	intTwo := 3

	// BASIC MATH OPS

	sum := intOne + intTwo
	diff := intOne - intTwo
	product := intOne * intTwo

	fmt.Printf("The sum of %d and %d is: %d\n", intOne, intTwo, sum)
	fmt.Printf("The differenc between %d and %d is: %d\n", intOne, intTwo, diff)
	fmt.Printf("The Product of %d and %d is: %d\n", intOne, intTwo, product)

	//ZERO CHECK AND DIVISION

	if intTwo == 0 {
		fmt.Println("Can not divide by 0 !")
	} else {
		div := intOne / intTwo
		fmt.Printf("%d / %d = %d\n", intOne, intTwo, div)
	}

	//GREATER THAN CHECK

	if intOne > intTwo {
		fmt.Println("The first number is greater than the second")
	} else {
		fmt.Println("The Second number is greater than the first")
	}

	//EVEN CHECK
	if intOne%2 == 0 {
		fmt.Println("First number is an even number")
	} else {
		fmt.Println("NOT an even number!!!")
	}

}
