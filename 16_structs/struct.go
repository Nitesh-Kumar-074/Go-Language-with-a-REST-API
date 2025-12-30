package main

import (
	"fmt"
	"time"
)

// Order struct

type order struct{
	id string
	amount float32
	status string
	createdAt time.Time //nanoseconds precision
}

func (o *order) changeStatus(status string){
	o.status = status //struct does dereferencing on its own
}

func (o order) getAmount() float32{
	return  o.amount
}

func newOrder(id string,amount float32,status string) *order{
	//intial setup goes here
	myOrder := order{
		id : id,
		amount: amount,
		status: status,
		createdAt: time.Now(),
	}

	return &myOrder
}

func main(){
	myOrder := order{
		id : "1",
		amount: 21.2,
		status: "Received",
	}

	// If you don't assign value to any field its value is assigned to zero value of that type

	fmt.Println("Order struct",myOrder)
	myOrder.createdAt = time.Now()

	fmt.Println(myOrder.status)
	myOrder.changeStatus("Confirmed")

	fmt.Println("Order struct",myOrder)
	fmt.Println(myOrder.getAmount())

	myOrder2 := newOrder("2",60.0,"received")
	fmt.Println(myOrder2.amount)

	//Anonymous struct
	language := struct {
		name string
		isGood bool
	} {"GoLang",true}

	fmt.Println(language)
}