package auth

import "fmt"

//function name 1st character small -> scope is only inside of the package
//function name 1s character capital -> scope is also for outside of the package

func LoginWithCredentials(username string, passowrd string) {
	fmt.Println("login using username",username,"and password ",passowrd)
}