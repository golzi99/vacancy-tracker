package main

import "fmt"

func main() {
	var age int

	fmt.Print("Enter age: ")
	fmt.Scan(&age)

	if age < 14 {
		fmt.Println("Рано работать")
	} else if age >= 14 && age <= 17 {
		fmt.Println("Можно на подработку")
	} else if age >= 18 {
		fmt.Println("Можно на полный день")
	}

	var salary int

	fmt.Println("Какая твоя ЗП?")
	fmt.Scan(&salary)

	switch {
	case salary < 200_000:
		fmt.Println("junior")
	case salary >= 200_000 && salary < 300_000:
		fmt.Println("middle")
	default:
		fmt.Println("senior")
	}
}
