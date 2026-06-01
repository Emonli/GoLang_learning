package main

import (
	"fmt"
	"github.com/Emonli/GoLang_learning/utilities"
)

type Book struct {
	name     string
	location string
	pages    int16
}


func print_menu() {
	fmt.Println("Menu:")
	fmt.Println("1 - Enter book details")
	fmt.Println("2 - Print book")
	fmt.Println("3 - Quit")
}

func enter_book() Book {
	var result Book
	result.name = utilities.Read_string("Enter the name of the book: ")
	result.location = utilities.Read_string("Enter book location: ")
	result.pages = int16(utilities.Read_int("Enter number of pages: "))
	return result
}

func print_book_details(object *Book) {
	fmt.Printf("Book name: %s\n", object.name)
	fmt.Printf("Book location: %s\n", object.location)
	fmt.Printf("Book pages: %v\n", object.pages)
}

func print_book_list(arr []Book) {
	fmt.Println("-- Book list --")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%v: %s\n", i+1, arr[i].name)
	}
}

func main() {
	var book_arr []Book
	var quit bool = false
	var input_int int16

	fmt.Printf("-- Book entry system --\n\n")
	book_arr = append(book_arr, enter_book())

	for !quit {
		print_menu()
		switch utilities.Read_int_range("option: ", 1, 3) {
		case 1:
			book_arr = append(book_arr, enter_book())
		case 2:
			print_book_list(book_arr)
			input_int = int16(utilities.Read_int_range("enter the book number: ", 1, len(book_arr)))
			print_book_details(&book_arr[input_int-1])
		case 3:
			quit = utilities.Read_bool("do you want quit? enter[y/n]: ")
		}
	}
}
