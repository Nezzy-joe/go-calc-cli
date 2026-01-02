package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Do: calculator <number1> <operator> <number2>")
		fmt.Println("Example: calculator 10 + 5")
		os.Exit(1)
	}

	num1Str := os.Args[1]
	operator := os.Args[2]
	num2Str := os.Args[3]

	num1, err1 := strconv.ParseFloat(num1Str, 64)
	num2, err2 := strconv.ParseFloat(num2Str, 64)

	if err1 != nil || err2 != nil {
		fmt.Println("Error: Invalid number format.")
		os.Exit(1)
	}

	var result float64

	switch operator {
	case "+":
		result = num1 + num2
	case "-":
		result = num1 - num2
	case "*", "x":
		result = num1 * num2
	case "/":
		if num2 == 0 {
			fmt.Println("Error: Cannot be divided by zero")
			os.Exit(1)
		}
		result = num1 / num2
	default:
		fmt.Printf("Error: Unsupported operator '%s'. Use +, -, *, or /.\n", operator)
		os.Exit(1)
	}

	fmt.Printf("Result: %f\n", result)
}
