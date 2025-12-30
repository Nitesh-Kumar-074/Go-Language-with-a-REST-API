package main

import (
	"fmt"

	"github.com/NiteshKumar74/GoLang/26_packages/auth"
	"github.com/NiteshKumar74/GoLang/26_packages/user"
)

// go mod init github.com/NiteshKumar74/GoLang

/*
PS C:\Users\DELL\Desktop\Java Advanced> go run "c:\Users\DELL\Desktop\Java Advanced\Go Language\26_packages\main.go"
Go Language\26_packages\main.go:6:2: no required module provides package github.com/NiteshKumar74/GoLang/26_packages/auth: go.mod file not found in current directory or any parent directory; see 'go help modules'
PS C:\Users\DELL\Desktop\Java Advanced> cd "c:\Users\DELL\Desktop\Java Advanced\Go Language\26_packages"
PS C:\Users\DELL\Desktop\Java Advanced\Go Language\26_packages> go run main.go
login using username Nitesh and password  0907

*/


//command :-  go get <package url>

//command :- go mod tidy => The dependencies which are used will remove indirect comment and also install dependencies if have imported in file but not installed using go get <package url>

func main(){
	auth.LoginWithCredentials("Nitesh","0907")

	session := auth.GetSession()
	fmt.Println("session",session)

	user1 := user.User{
		Name : "Nitesh Kumar",
		Email : "niteshkumar@gmail.com",
		Password : "1245",
	}

	fmt.Println(user1)


}