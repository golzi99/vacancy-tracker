package main

import "fmt"

func main() {
	var price = 990.00
	tarife := "Premium"
	var discount = 15.0
	var total float64
	month := 12

	total = (price - price*discount*0.01) * float64(month)

	fmt.Println("===== ЧЕК GoFlix =====")
	fmt.Println("Тариф:", tarife)
	fmt.Println("Месяцев:", month)
	fmt.Printf("Базовая цена: %.2f руб/мес\n", price)
	fmt.Printf("Скидка: %d%% \n", int(discount))
	fmt.Printf("Итого: %.2f руб", total)
}
