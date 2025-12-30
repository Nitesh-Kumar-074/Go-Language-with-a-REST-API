package main

import (
	"fmt"
	"slices"
)

/*
slice -> dynamic
most used construct in go
useful methods
*/

func main(){
	//uninitialized slice is nil
	var nums[] int

	fmt.Println(nums == nil)
	fmt.Println(len(nums))

	var nums2 = make([]int,0,5) //initial size = 2, capacity = 5
	//using 0 for intial size for empty slice

	fmt.Println(nums2 == nil)
	fmt.Println(nums2)
	//capacity -> maximum numbers of elements can fit
	fmt.Println(len(nums2))
	fmt.Println(cap(nums2))
	
	//nums2[0] = 9 //=> error because current  length <= index

	for i := range(6){
		nums2 = append(nums2, i)
	}

	nums2[0] = 9

	fmt.Println(nums2)
	fmt.Println(len(nums2))
	fmt.Println(cap(nums2))


	var nums3 = make([]int,0,5)
	nums3 = append(nums3, 9)
	var nums4 = make([]int,len(nums3))
	nums3 = append(nums3, 10)
	
	//copy function
	fmt.Println(nums3,nums4)
	copy(nums4,nums3)   // dest, src
	fmt.Println(nums3,nums4)

	//only upto size is copied


	//slice operator

	var nums5 = []int{1,2,3}
	fmt.Println(nums5[0:2])
	fmt.Println(nums5[1:])

	
	//slice package
	var nums6 = []int{1,2,3}
	fmt.Println(slices.Equal(nums5,nums6))

}