package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func multiply(a,b int,c,d string) int{
	fmt.Println(c,d)
	return a*b;
}

func getLanguages() (string,string,string){
	return "Java","GO lang","Javascript"
}

//Passing function as arguments

func func1(fn func(a int) int ,b int){
	fmt.Println(fn(b));
}

func fn1(param1 int) int{
	return 2*param1;
}

func fn2(param2 int) func(a,b int) int{
	return func(a,b int) int{
		return a+b+param2;
	}
}

func grandFuncion(childFunction func(a,b int) int,a1 int,b1 int) func(c,d int) int{
	var res int = 0;
	res = childFunction(a1,b1);
	return func(c int,d int) int{
		return res+c+d;
	}
}

func childFunction(a int,b int) int{
	return a+b
}

func main() {
	var result int = add(4, 5)
	fmt.Println(result)
	fmt.Println(multiply(3,4,"a,b int,c,d string is same as","a int,b int,c string,d string"))
	fmt.Println(getLanguages())

	//Passing function as argument
	fmt.Println("---------Passing function as arguments-----------")
	func1(fn1,5);

	fmt.Println("---------Returning function from a function-------")
	fmt.Println(fn2(2)(3,4))

	fmt.Println("----------Return type = function, Parameter type = function-----------------")
	fmt.Println(grandFuncion(childFunction,1,2)(3,4))
}