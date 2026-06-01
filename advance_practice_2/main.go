package main

import (
	"fmt"
	"time"
)

func citation_add(num_a *int, num_b *int)  {
	*num_a += *num_b
}

func print_arr_with_delay(arr []int){
	for i := 0; i < len(arr); i++{
		fmt.Println(arr[i])
		time.Sleep(1 * time.Second)
	}
}

func main() {
	var int_arr [3]int32
	int_arr[0] = 0
	int_arr[1] = 1
	int_arr[2] = 2
	var int_arr_2 []int32 = []int32{1, 2, 3}

	// map
	var myMap = map[string]uint8{"Emon":18, "Joe":16}		
	var free_arr []int
	fmt.Println(int_arr[0])
	fmt.Println(int_arr[1:3])
	fmt.Println(int_arr_2[1:3])
	const name string = "Emon"
	fmt.Println(name)
	fmt.Printf("the length is %v with capacity %v\n", len(int_arr_2), cap(int_arr_2))
	int_arr_2 = append(int_arr_2, 4)
	fmt.Printf("the length is %v with capacity %v\n", len(int_arr_2), cap(int_arr_2))

	fmt.Println(myMap["Emon"])
	for i := 0; i < 10; i++ {
		free_arr = append(free_arr, i+1)
	}
	fmt.Println(free_arr[0:10])
	print_arr_with_delay(free_arr)

	var i int16 = 0
	var counter int16 = 0

	for i<10{
		if free_arr[i]%2 == 0{
			counter ++	
		}
	i++
	}
	fmt.Printf("ther are %v even numbers in array\n", counter)

	var num_1 int = 100
	var num_2 int = 20
	citation_add(&num_1, &num_2)
	fmt.Println(num_1)
}
