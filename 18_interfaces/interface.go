package main

import "fmt"

type paymenter interface{
	pay(amount float32) //bool
}

type payment struct{
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	// razorpayPaymentGw := razorPay{}
	// razorpayPaymentGw.pay(amount)

	// stripePaymentGw := stripe{}
	// stripePaymentGw.pay(amount)
	p.gateway.pay(amount)
}

type razorPay struct{}

func (r razorPay) pay(amount float32) {
	//logic to make payment
	fmt.Println("Making payment using razor pay",amount)
}

type stripe struct{}

func (s stripe) pay(amount float32){
	fmt.Println("Making payment using stride",amount)
}

type fakePayment struct{}

func (f fakePayment) pay(amount float32){
	fmt.Println("Making payment using fakePayment",amount)
}


func main() {
	stripePaymentGateway := stripe{}
	// razorpayPaymentGw := razorPay{}
	newPayment := payment{
		gateway: stripePaymentGateway,
	}
	newPayment.makePayment(100)

	razorpayPaymentGw := razorPay{}
	newPayment2 := payment{
		gateway: razorpayPaymentGw,
	}
	newPayment2.makePayment(100)


	fakePaymentGw := fakePayment{}
	newPayment3 := payment{
		gateway: fakePaymentGw,
	}
	newPayment3.makePayment(100)
}