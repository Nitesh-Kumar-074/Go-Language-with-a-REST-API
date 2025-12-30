package main

import "fmt"

func main() {
	// var name string = "Nitesh"

	var name = "Nitesh"

	var isAdult = true

	var age int = 23

	//If you declare a variable then you must use it else you have to delete it
	fmt.Println(name)
	fmt.Println(isAdult)
	fmt.Println(age)

	//shorthand syntax

	college := "NITP"
	//variable declared and assigned at the same time and only inside function
	fmt.Println(college)

	//var price float32 = 21.2
	// var price = 21.2
	price := 21.2
	fmt.Println(price)

}