package main

import (
	"errors"
	"fmt"
)

// calculate выполняет математическую операцию
func calculate(a, b float64, operator string) (float64, error) {
	switch operator {
	case "+":
		return a + b, nil

	case "-":
		return a - b, nil

	case "*":
		return a * b, nil

	case "/":
		if b == 0 {
			return 0, errors.New("нельзя делить на 0")
		}
		return a / b, nil

	default:
		return 0, errors.New("неизвестный оператор")
	}
}

func main() {
	var a, b float64
	var operator string

	fmt.Print("Введите пример (например: 5 + 3): ")

	n, err := fmt.Scan(&a, &operator, &b)
	if err != nil || n != 3 {
		fmt.Println("Ошибка ввода")
		return
	}

	// вызываем функцию вычисления
	result, err := calculate(a, b, operator)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Printf("%.2f %s %.2f = %.2f\n", a, operator, b, result)
}
