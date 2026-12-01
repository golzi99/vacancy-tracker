package main

import (
	"fmt"
	"math/rand/v2"
)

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

	for i := 1; i <= 10; i++ {
		fmt.Println(i * 7)
	}

	var total int
	for i := 1; i <= 100; i++ {
		total += i
	}
	fmt.Println(total)

	answer := rand.IntN(100) + 1
	var guess int
	for {
		fmt.Print("Угадай число ", answer, " ")
		fmt.Scan(&guess)

		if guess == answer {
			fmt.Println("ПОБЕДА!")
			break
		}
	}
}
