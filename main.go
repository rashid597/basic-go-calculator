package main

import "fmt"

func main() {

	var num1, num2, action int

	fmt.Println("Calculator")

	for {
		fmt.Println("Enter first number")
		fmt.Scanln(&num1)

		fmt.Println("Enter second number")
		fmt.Scanln(&num2)

		fmt.Println("Choose action:")
		fmt.Println("1 for addition")
		fmt.Println("2 for subtraction")
		fmt.Println("3 for multiplication")
		fmt.Println("4 for division")
		fmt.Println("0 to exit")
		fmt.Scanln(&action)

		switch action {
		case 0:
			fmt.Println("Calculator exited")
		case 1:
			fmt.Println("Addition: ", num1+num2)
		case 2:
			fmt.Println("Subtraction: ", num1-num2)
		case 3:
			fmt.Println("Multiplication: ", num1*num2)
		case 4:
			fmt.Println("Division: ", num1/num2)

		default:
			fmt.Println("Invalid action")
		}

		if action == 0 {
			break
		}
	}

}
