package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string
	Salary  int
	Grade   string
}

func main() {
	var vacancies []Vacancy

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "add":
			if len(parts) != 4 {
				fmt.Println("мало аргументов")
				continue
			}
			salary, err := strconv.Atoi(parts[3])
			if err != nil || salary <= 0 {
				fmt.Println("ЗП указана неверно")
				continue
			}

			vacancies = append(vacancies, Vacancy{parts[1], salary, parts[2]})
		case "list":
			for _, vacancy := range vacancies {
				fmt.Println(vacancy)
			}
		case "top":
			if len(parts) != 2 {
				fmt.Println("мало аргументов")
				continue
			}

			countList, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("не понял сколко вакансий надо вывести")
				continue
			}

			sorted := slices.Clone(vacancies)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Salary > sorted[j].Salary
			})

			if countList > len(sorted) {
				countList = len(sorted)
			}

			for i := 0; i < countList; i++ {
				fmt.Println(sorted[i])
			}
		case "exit":
			fmt.Println("Выход из программы")
			return
		default:
			fmt.Println("не знаю такую команду")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения ввода:", err)
		return
	}
}
