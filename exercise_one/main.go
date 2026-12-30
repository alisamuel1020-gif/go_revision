//Getting Started

package main

import (
	"fmt"
)

var full_name string = "Samuel Ali"
var university string = "Joseph Sarwuan Tarka University "
var department = "Computer Science"
var current_level = "400 level(final year)"
var training_field = "Software Engineering"

func main() {
	fmt.Printf("Name: %s\nUniversity: %s\nDepartment: %s\nCurrent level: %s\nTraining Field: %s\n",
		full_name,
		university,
		department,
		current_level,
		training_field)
}
