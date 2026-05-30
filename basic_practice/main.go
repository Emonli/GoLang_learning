package main

import "fmt"

func main() {
	var intNum int = 32767
	intNum++
	fmt.Println(intNum)

	var floatNum float64 = 1.5
	fmt.Println(floatNum)

	var result float64 = float64(intNum) + floatNum
	fmt.Println(result)

	var message string = "Hello" + " " + "World"
	fmt.Println(message)
	fmt.Println(len(message))
	fmt.Println(len("你好"))

	var myBool bool = false
	fmt.Println(myBool)

	num1, num2 := 1, 2
	fmt.Println(num1, num2)

	const pi float64 = 3.1415926
	fmt.Println(pi)
}

