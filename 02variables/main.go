package main

import "fmt"

const LoginToken string = "ashbdcdjdn" //capital Letter means public variable

//jwtToken := 300000
//inside any method you are allowed to use := operator but outside u r not
//but if you want to use := operator outside any method then you have to use var keyword

var jwtToken int = 300000

func main() {
	var username string = "aashi"
	fmt.Println(username)
	fmt.Printf("Variable is of type: %T\n", username)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type: %T\n", isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type: %T\n", smallVal)

	var smallFloat float32 = 255.45598909
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type: %T\n", smallFloat)

	// default values and some aliases
	var anotherVariable int
	fmt.Printf("Variable is of type: %T \n", anotherVariable)

	// implicit type
	var website = "aashi.com"
	fmt.Println(website)

	//no var style
	numberOfUser := 3000
	fmt.Println(numberOfUser)

	fmt.Println(LoginToken)
	fmt.Printf("Variable is of type: %T \n", LoginToken)
}
