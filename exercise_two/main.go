//Student Information

package main

import (
	"fmt"
)

func main() {
	const name = "Ali Samuel"
	var age int = 24
	department := "Computer Science"
	cgpa := 3.59
	isOnSiwes := true
	newAge := float64(age)
	const passMark = 40

	fmt.Printf("Name: %s\nDepartment: %s\nCGPA: %.2f\nCurrently on SIWES: %t\nFloated Age: %f\nPass Mark: %d\n",
		name,
		department,
		cgpa,
		isOnSiwes,
		newAge,
		passMark,
	)
}
