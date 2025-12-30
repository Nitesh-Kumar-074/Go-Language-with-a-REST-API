package main

import (
	"fmt"
	"maps"
)

func main() {
	//creating map

	m := make(map[string]string)

	// setting an element
	m["name"] = "golang"
	m["area"] = "backend"

	//get an element
	fmt.Println(m["name"],m["area"])
	fmt.Println(m["phone"])
	//Important : If key does not exist on the map then it returns zero value


	m2 := make(map[string]int)
	m2["age"] = 23
	m2["price"] = 50
 	fmt.Println(m2["phone"])
	fmt.Println(len(m2))

	delete(m2,"price")
	fmt.Println(len(m2))

	clear(m2)
	fmt.Println(m2)


	m3 := map[string]int{"price":40,"phones":90}
	fmt.Println(m3)

	_,ok := m3["phone"]

	if ok{
		fmt.Println("all ok")
	}else{
		fmt.Println("not ok")
	}

	m4 := map[string]int{"price":40,"phones":90}
	fmt.Println(maps.Equal(m3,m4))

}