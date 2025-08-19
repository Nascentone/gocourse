package main

import "fmt"

type Employee struct {
	FirstName string
	LastName  string
	Age       int
}

func main() {
	// Pascal Case
	// Eg. CalculateArea, UserInfo, NewHTTPRequest
	// Structs, interfaces, enums

	// Snake case
	// Eg. user_id, first_name, http_request

	//Upper case
	//Constants

	//Mixed Case
	//Eg javaScript, htmlDocument, isValid

	const MAXRETRIES = 5

	var employeeId = 1001
	fmt.Print("EmployeeID: ", employeeId)
}