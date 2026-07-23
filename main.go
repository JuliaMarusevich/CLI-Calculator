package main

import "fmt"

func getInput() float64 {
	var a float64
	for {
		_, err := fmt.Scan(&a)
		if err == nil {
			return a
		}
		fmt.Println("Error: please enter a number")
	}
}

func getSymbol() string {
	var c string
	for {
		_, err := fmt.Scan(&c)
		if err == nil {
			return c
		}
		fmt.Println("Error: please enter a symbol")
	}
}

func main() {
	for {
		var (
			a      float64
			b      float64
			c      string
			choice int
			result float64
		)

		fmt.Println("Enter the first number:")
		a = getInput()
		fmt.Println("Enter the second number:")
		b = getInput()

		fmt.Println("Select a symbol: +, -, *, /")
		c = getSymbol()

		fmt.Printf("Your example: %v %s %v\n", a, c, b)

		switch c {
		case "+":
			result = a + b

		case "-":
			result = a - b

		case "*":
			result = a * b

		case "/":
			if b == 0 {
				fmt.Println("Division by zero is not allowed")
				continue
			}
			result = a / b

		default:
			fmt.Println("Invalid symbol")
			continue
		}

		fmt.Printf("Result: %v\n", result)

		fmt.Println("Do you want to exit? (1 - yes, 0 - no)")
		fmt.Scan(&choice)

		switch choice {
		case 0:
			continue

		case 1:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid input")
		}
	}
}
