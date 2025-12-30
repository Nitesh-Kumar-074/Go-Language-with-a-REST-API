package main

import "fmt"

//iterating over data structures
func main(){
	nums := []int{1,2,3,4,5,6,7,8,9,10}

	// for i := range(len(nums)){
	// 	fmt.Print(nums[i]," ")
	// }

	sum := 0

	for i,num := range nums{
		sum += num
		fmt.Print(i,"->",num,"  ")
	}
	fmt.Println()
	fmt.Println(sum)

	var m = make(map[string]string)
	m["name"] = "Nitesh"
	m["age"] = "23"

	for key,value := range m{
		fmt.Println(key,"->",value)
	}

	//unicode code point rune

	//i -> starting byte of rune
	//300 -> 1 byte, 2 byte
	for i,c := range "golang"{
		fmt.Println(i,c,string(c))
	}

	
}