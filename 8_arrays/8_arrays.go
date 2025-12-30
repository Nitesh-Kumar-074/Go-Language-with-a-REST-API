package main

import "fmt"

//numbered sequence of specific length
func main(){
	var nums[4]int

	//array length
	fmt.Println(len(nums))

	nums[0] = 1
	nums[1] = 2
	fmt.Println(nums[0])

	fmt.Println(nums)

	var vals[2] bool;
	fmt.Println(vals)


	var names[3] string
	names[0] = "golang"
	fmt.Println(names)

	//int -> 0, string -> "", bool -> false


	//initializing during declaration
	nums2 := [3]int{1,2,3}
	fmt.Println(nums2)

	nums3 := [2][2]int{{1,2},{3,4}}
	fmt.Println(nums3)


	/*
	fixed size, that is predictable
	memory optimization
	constant time access
	*/
}