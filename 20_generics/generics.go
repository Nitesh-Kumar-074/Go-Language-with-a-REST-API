

package main

import "fmt"

func printSlice[T any,V any](items []T,name V) {
	//any
	//interface{}
	//int | string | bool | float32
	// comparable -> struct allowed but whose all fields are comparable  : I need to understand this
	for _, ele := range items {
		fmt.Print(ele," ",name," ; ")
	}
	fmt.Println()
}

type stack[T any] struct{
	elements []T
}

type address struct{
	city string
	state string
}

type profile struct{
	name string
	address address
}

func testingComparable[T comparable](arr []T){
	for _,ele := range arr{
		fmt.Println(ele)
	}
}

func main() {
	nums := []int{1,2,3,5}
	names := []string{"Java","Golang"}
	printSlice(names,74)
	printSlice(nums,"Nitesh")

	stack1 := stack[int]{
		elements: []int{1,2,3},
	}
	stack2 := stack[string]{
		elements: []string{"Java","Javascript"},
	}

	fmt.Println(stack1)
	fmt.Println(stack2)

	people := []profile{profile{
		name : "Nitesh",
		address: address{
			city: "Katihar",
			state: "Bihar",
		},
	},{
		name : "Roshan",
		address:  address{
			city: "Katihar",
			state: "Bihar",
		},
	}}

	testingComparable(people)

}