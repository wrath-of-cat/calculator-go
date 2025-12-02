package main

import "fmt"

func main() {
	fmt.Println("Welcome to the calculator program!")
	fmt.Println("These are the following options : ")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")
	var option int
	fmt.Println("Enter an option : ")
	fmt.Scan(&option)
	switch option {
	case 1:
		{
			fmt.Println("Enter the operands : ")
			var x, y int
			fmt.Scan(&x, &y)
			result := x + y
			fmt.Println("Result is : ", result)
		}

	case 2:
		{
			fmt.Println("Enter the operands : ")
			var x, y int
			fmt.Scan(&x, &y)
			result := x - y
			fmt.Println("Result is : ", result)
		}

	case 3:
		{
			fmt.Println("Enter the operands : ")
			var x, y int
			fmt.Scan(&x, &y)
			result := x * y
			fmt.Println("Result is : ", result)
		}

	case 4:
		{
			fmt.Println("Enter the operands : ")
			var x, y int
			fmt.Scan(&x, &y)
			result := x / y
			fmt.Println("Result is : ", result)
		}

	default:
		{
			fmt.Println("Please enter a valid option!")
		}
	}
}
