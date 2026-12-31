// Student Grading System

package main

import (
	"fmt"
)

func main() {
	score := 169

	if score > 100 || score < 0 {
		fmt.Println("Invalid score!")
		return
	}
	if score > 69 {
		fmt.Println("Grade: A")
		fmt.Println("Excellent Result Keep it up")
	} else if score > 59 {
		fmt.Println("Grade: B")
		fmt.Println("Very Good Result Keep it up")
	} else if score > 49 {
		fmt.Println("Grade: C")
		fmt.Println("Good Result you can do better")
	} else if score > 44 {
		fmt.Println("Grade: D")
		fmt.Println("Fair grade you can do better")
	} else if score > 39 {
		fmt.Println("Grade: E")
		fmt.Println("Poor grade you can do better")
	} else {
		fmt.Println("Grade: F")
		fmt.Println("A very poor result you can do better than this")
	}
}
