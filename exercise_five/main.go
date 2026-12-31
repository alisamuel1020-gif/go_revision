// Number Analyser
package main

import (
	"fmt"
)

func main() {

	//Printing 1 to 50
	for i := 1; i <= 50; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println("")

	//Printing Even numbers between 1 and 50
	for i := 2; i <= 50; i += 2 {
		fmt.Printf("%d ", i)
	}
	fmt.Println("")

	//Printing odd numbers between 1 and 50
	for i := 1; i <= 50; i += 2 {
		fmt.Printf("%d ", i)
	}
	fmt.Println("")

	//Skiping multiples of 5
	for i := 1; i <= 50; i++ {
		if i%5 == 0 {
			continue
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println("")

	//Stoping at 35
	for i := 1; i <= 50; i++ {
		if i == 35 {
			break
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println("")

	//Bonus
	for i := 1; i <= 6; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println("")
	}

}
