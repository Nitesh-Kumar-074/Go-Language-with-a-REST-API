package main

import "fmt"

const age = 23

func main() {
	const name string = "Nitesh Kumar"
	// can't alter values

	fmt.Println(age)

	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port)

}