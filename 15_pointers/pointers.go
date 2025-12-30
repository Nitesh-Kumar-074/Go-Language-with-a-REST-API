package main

import "fmt"

func changeNum(num int) {
	num = 5
	fmt.Println("In changeNum",num)
}

func changeNum2(num *int){
	*num = 5
	fmt.Println("In changeNum2",*num)
}

func main() {
	num := 1
	changeNum(num)
	fmt.Println("In main function",num)
	fmt.Println("Memory address ",&num)
	changeNum2(&num)
	fmt.Println("In main function",num)

}