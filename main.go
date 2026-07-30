package main

import "fmt"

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
		getInput(&a, "Error: please enter a number")

		fmt.Println("Enter the second number:")
		getInput(&b, "Error: please enter a number")

		fmt.Println("Select a symbol: +, -, *, /")
		getInput(&c, "Error: please enter a symbol")

		fmt.Printf("Your expression: %v %s %v\n", a, c, b)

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
		getInput(&choice, "Error: please enter 1 or 0")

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

// getInput reads a value from standard input.
func getInput(value any, msg string) {
	for {
		_, err := fmt.Scan(value)
		if err == nil {
			return
		}

		fmt.Println(msg)
	}
}
