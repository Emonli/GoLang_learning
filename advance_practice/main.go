package main

import (
	"errors"
	"fmt"
)

func GCD(x int, y int) (int, error) {
	var temp int
	var err error
	var result int
	if x < 0 || y < 0 {
		err = errors.New("arguments must be natural number")
		return 0, err
	}
	for {
		if y == 0 {
			break
		}
		result = y
		if x > y{
			temp = x
			x = y
			y = temp
		}
		y = y%x
	}

	return result, err
}

func main() {
	print_init()
	var result, remainder, err = intDivision(40, 0)

	//if & else
	if err != nil {
		fmt.Printf(err.Error())
	} else {
		fmt.Printf("Division result: %v, remainder: %v\n", result, remainder)
	}

	//switch
	switch {
	case err != nil:
		fmt.Printf("%v\n", err)
	case remainder == 0:
		fmt.Println("divisor cannot be 0")
	default:
		fmt.Printf("Division result: %v, remainder: %v\n", result, remainder)
	}

	var gcd int
	gcd, err = GCD(20,50)
	if err != nil {
		fmt.Printf(err.Error())
	} else {
		fmt.Printf("greatest common devisor is: %v", gcd)
	}

}
func print_init() {
	fmt.Println("Hello World!")
}

func intDivision(numerator int, divisior int) (int, int, error) {
	var err error
	if divisior == 0 {
		err = errors.New("cannot divide by zero")
		return 0, 0, err
	}
	result := numerator / divisior
	remainder := numerator % divisior
	return result, remainder, err
}
