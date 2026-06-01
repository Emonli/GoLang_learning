package utilities

import (
	"fmt"
)

func Read_int(prompt string) int {
	fmt.Print(prompt)
	var result int
	for true {
		_, err := fmt.Scanln(&result)
		if err != nil {
			fmt.Println("Please ender an integer")

			var discard string
			fmt.Scanln(&discard)
			fmt.Print(prompt)

		} else {
			break
		}
	}
	return result
}

func Read_int_range(prompt string, min int, max int) int {
	fmt.Print(prompt)
	var result int
	for true {
		_, err := fmt.Scanln(&result)
		if err != nil {
			fmt.Println("Please ender an integer")

			var discard string
			fmt.Scanln(&discard)
			fmt.Print(prompt)

		} else if result < min || result > max {
			fmt.Printf("Please enter an integer between %v to %v", min, max)
		} else {
			break
		}
	}
	return result
}

func Read_string(prompt string) string {
	fmt.Print(prompt)
	var result string
	fmt.Scanln(&result)
	return result
}

func Read_bool(prompt string) bool {
	fmt.Print(prompt)
	var input string
	for true {
		fmt.Scanln(&input)
		if input != "y" && input != "n" {
			fmt.Println("Please enter y or n ")
		} else {
			break
		}
	}
	if input == "y" {
		return true
	} else {
		return false
	}
}
