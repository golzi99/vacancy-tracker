package main

import "fmt"

const taxRate = 0.13
const usdRate = 90.0

func main() {
	fmt.Printf("%.2f $\n", getMoney(300_000))
	fmt.Println(getGraid(250_000))
	fmt.Println(avgSalary([]int{180000, 320000, 250000, 450000}))
}

func getMoney(salary int) float64 {
	return float64(salary) * (1 - taxRate) / usdRate
}

func getGraid(salary int) string {
	//switch {
	//case salary < 200_000:
	//	return "Junior"
	//case salary >= 200_000 && salary < 400_000:
	//	return "Middle"
	//default:
	//	return "Senior"
	//}
	//Выше мой вариант, но ниже правильнее

	if salary >= 400000 {
		return "Сеньор"
	}
	if salary >= 200000 {
		return "Мидл"
	}
	return "Джун"
}

func avgSalary(salaries []int) int {
	if len(salaries) == 0 {
		return 0
	}

	avgSum := 0
	for _, salary := range salaries {
		avgSum += salary
	}
	return avgSum / len(salaries)
}
