package main

import "fmt"

func main() {
	var price = 990.00
	tarife := "Premium"
	var discount = 15.0
	var total float64
	month := 12
	totalLenghtFilm := 8520
	var hour, minutes, sec int
	fileSize := 4_831_838_208
	var convertFileSize float64

	total = (price - price*discount*0.01) * float64(month)
	hour = totalLenghtFilm / 3600
	minutes = (totalLenghtFilm % 3600) / 60
	sec = totalLenghtFilm % 60
	convertFileSize = float64(fileSize) / 1_073_741_824

	fmt.Println("===== ЧЕК GoFlix =====")
	fmt.Println("Тариф:", tarife)
	fmt.Println("Месяцев:", month)
	fmt.Printf("Базовая цена: %.2f руб/мес\n", price)
	fmt.Printf("Скидка: %d%% \n", int(discount))
	fmt.Printf("Итого: %.2f руб\n", total)
	fmt.Printf("Длительность фильма: %d ч %d мин %d сек\n", hour, minutes, sec)
	fmt.Printf("Размер файла: %.2f Гб\n", convertFileSize)
}
