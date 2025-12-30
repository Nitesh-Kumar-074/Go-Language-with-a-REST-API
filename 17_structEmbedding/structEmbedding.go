package main

import "fmt"

type customer struct {
	customerId int32
	name       string
	phone      string
}

type order struct {
	itemId   int32
	itemName string
	quantity int
	customer
}

func changeCustomerPhone(o *order) {
	o.customer.phone = "98359"
}

func main() {
	// newCustomer := customer{
	// 	customerId: 8,
	// 	name : "Roshan",
	// 	phone: "65321",
	// }
	myOrder := order{
		itemId:   1,
		itemName: "Macbook",
		quantity: 1,
		// customer : newCustomer
		customer: customer{
			customerId: 9,
			name:       "Nitesh",
			phone:      "78954",
		},
	}
	changeCustomerPhone(&myOrder)

	fmt.Println(myOrder)
}