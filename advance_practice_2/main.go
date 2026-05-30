package main

import (
	"fmt"
)

func main() {
	var int_arr [3]int32
	int_arr[0] = 0
	int_arr[1] = 1
	int_arr[2] = 2
	var int_arr_2 []int32 = []int32{1, 2, 3}

	// map
	var myMap map[string]int16 = make(map[string]int16)
		
	var free_arr []int
	fmt.Println(int_arr[0])
	fmt.Println(int_arr[1:3])
	fmt.Println(int_arr_2[1:3])
	const name string = "Emon"
	fmt.Println(name)
	fmt.Printf("the length is %v with capacity %v\n", len(int_arr_2), cap(int_arr_2))
	int_arr_2 = append(int_arr_2, 4)
	fmt.Printf("the length is %v with capacity %v\n", len(int_arr_2), cap(int_arr_2))

	fmt.Println(myMap)
	for i := 0; i < 10; i++ {
		free_arr = append(free_arr, i+1)
	}
	fmt.Println(free_arr[0:10])
	var i int16 = 0
	var counter int16 = 0

	for i<10{
		if free_arr[i]%2 == 0{
			counter ++	
		}
		i++
	}
	fmt.Printf("ther are %v even numbers in array\n", counter)
}
