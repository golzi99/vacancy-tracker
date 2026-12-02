package main

import "fmt"

func main() {
	langs := map[string]int{
		"python": 100_000,
		"ruby":   150_000,
		"go":     200_000,
	}

	var userLang string

	fmt.Print("Enter user language: ")
	fmt.Scanln(&userLang)

	salary, ok := langs[userLang]
	if !ok {
		fmt.Println("You need to add a salary language")
	} else {
		fmt.Println("You have ", salary, " of ", userLang)
	}
}
