package main

import "fmt"

func main() {
	age := 19

	if age >= 18 {
		fmt.Println("Person is an adult")
	} else if age == 17{
		fmt.Println("Person will be adult on upcoming birthday")
	} else{
		fmt.Println("Person is not an adult")
	}

	var role string = "Admin"
	var isAllowed bool = false

	if role == "Admin" && isAllowed{
		fmt.Println("Access granted")
	}else{
		fmt.Println("Access not granted")
	}

	if age := 15; age >= 18{
		fmt.Println("Person is an adult ",age)
	} else{
		fmt.Println("Person is not an adult ",age)
	}

	// go does not have ternary operator 
}