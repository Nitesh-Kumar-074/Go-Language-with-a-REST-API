package main

import "fmt"

func sum(nums ...int) int {
	var sum int = 0
	for _, ele := range nums {
		sum += ele
	}
	return sum
}

func printAnyType(arr ...interface{}){
	fmt.Println("Values are")
	for _,ele := range arr{
		fmt.Print(ele," ")
	}
	fmt.Println()
}

func main() {
	fmt.Println(sum(1,2,3,4,5,6,7,8,9,10))
	printAnyType(74,"Nitesh","Kumar",",","Oracle",21.2)
	
	arr := []int{3,4,5,6}
	fmt.Println(sum(arr...))
}