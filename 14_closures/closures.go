package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count += 1
		return count
	}
}

func main() {
	increment2 := counter()
	increment := counter()
	fmt.Println("Count = ",increment())
	fmt.Println("Count = ",increment())
	fmt.Println("Count = ",increment())
	fmt.Println("Count = ",increment2())
	fmt.Println("Count = ",increment2())

	
}