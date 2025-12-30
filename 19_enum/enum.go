package main

import "fmt"

//enumerated types

// type MyType string

// type OrderStatus int
// const (
// 	Received OrderStatus = iota
// 	Confirmed
// 	Prepared
// 	Delivered
// )

type OrderStatus string

const (
	Received  OrderStatus = "received"
	Confirmed OrderStatus = "confirmed"
	Prepared  OrderStatus = "prepared"
	Delivered OrderStatus = "delivered"
)

func changeOrderStataus(status OrderStatus) {
	fmt.Println("Changing status to ", status)
}

func main() {
	changeOrderStataus(Confirmed)
}
