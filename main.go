package main

import "fmt"

const taxRate = 0.13

func main() {
	var totalTax float64

	for i := 0; i < 3; i++ {
		var salary float64

		fmt.Printf("Введите месячную зарплату сотрудника №%d: ", i+1)
		fmt.Scan(&salary)

		totalTax += salary * taxRate * 12
	}

	fmt.Printf("Общая сумма налогов трех сотрудников за год: %.2f руб.\n", totalTax)
}
