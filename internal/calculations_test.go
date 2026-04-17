package internal

import "fmt"

func ExampleMask() {
	fmt.Println(Mask("1233435436312678"))
	fmt.Println(Mask("8888888888888888"))
	fmt.Println(Mask("abdsderfvderfswe"))
	fmt.Println(Mask("123456"))
	fmt.Println(Mask(""))
	//Output:
	//1233 **** **** 2678
	//8888 **** **** 8888
	//abds **** **** fswe
	//
	//
}
