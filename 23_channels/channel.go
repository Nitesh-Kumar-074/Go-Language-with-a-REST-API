package main

import (
	// "math/rand"
	"fmt"
	"time"
)

// import "fmt"


//sending
func processNum(numChan chan int){
	for num := range numChan{
		fmt.Println("Processing number ",num)
		time.Sleep(time.Second)
	}
}


//receive
func sum(result chan int,num1 int,num2 int){
	sum := num1+num2
	result <- sum
}


//Wait group using channels
//go routine synchronizer
func task(done chan bool){
	defer func(){done <- true}()
	fmt.Println("Processing...")
}


func emailSender(emailChan chan string,done chan bool){
	defer func ()  {
		done <- true	
	}()
	for email := range emailChan{
		fmt.Println("sending email to",email)
		time.Sleep(time.Second)
	}
}


func receiveOnlyChannel(emailChan <-chan string){
	// emailChan <- "hello@gmail.com"
	//error because its receive only channel
}

func sendOnlyChannel(emailChan chan<- string){
	// res := <-emailChan
	//error because it is send only channel
}


func main() {

	chan1 := make(chan int)
	chan2 := make(chan string)

	go func(){chan1 <- 74}()
	go func(){chan2 <- "Nitesh"}()


	for i:=0;i<2;i++{
		select{
		case chan1val := <-chan1:
			fmt.Println("Received data from chan1",chan1val)
		case chan2val := <-chan2:
			fmt.Println("Received data from chan2",chan2val)
		}
	}










	// //buffered channel
	// emailChan := make(chan string,5)
	// done := make(chan bool)

	// go emailSender(emailChan,done)

	// for i:=1;i<=5;i++{
	// 	emailChan <- fmt.Sprintf("%d@gmail.com",i)
	// }
	// fmt.Println("done sending")

	// //this is important
	// close(emailChan)
	// <-done



	//No deadlock because of a buffer channel
	// emailChan <- "one@gmail.com"
	// emailChan <- "two@gmail.com"
	// emailChan <- "three@gmail.com"

	// for  range 3{
	// 	fmt.Println(<-emailChan)
	// }






	// done := make(chan bool)
	// go task(done)

	// <- done  //block




	// result := make(chan int)

	// go sum(result,4,5)
	// res := <- result  //blocking

	// fmt.Println(res)



	
	/*numChan := make(chan int)

	go processNum(numChan)

	for{
		numChan <- rand.Intn(100)

	}*/

	// time.Sleep(time.Second*2)











	//Deadlock

	// messageChan := make(chan string)

	// messageChan <- "ping"  //blocking

	// message := <-messageChan

	// fmt.Println(message)
}