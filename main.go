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

	films := []string{"Темный рыцарь", "Мстители", "Джокер", "Дюна"}
	shedule := []string{"10:00", "13:00", "16:00", "19:00"}
	halls := 3
	countRunes := 0

	for i := 1; i <= halls; i++ {
		fmt.Printf("Зал %d:\n", i)
		for idx, film := range films {
			for range film {
				countRunes++
			}
			fmt.Printf("%s - %s runes: %d\n", shedule[idx], film, countRunes)
			countRunes = 0
		}
	}

search:
	for i := 1; i <= halls; i++ {
		for idx, film := range films {
			if film == "Джокер" {
				fmt.Println("")
				fmt.Printf("%s - %s в Зале %d\n", shedule[idx], film, i)
				break search
			}
		}
	}
}

func ticketPrice(price int, isEvening, isWeekend bool) int {
	if isEvening {
		price += 50
	}
	if isWeekend {
		price += 100
	}
	return price
}

func formatReceipt(name string, ticketCount, price int) (string, int) {
	total := ticketCount * price
	receipt := fmt.Sprintf(
		"Фильм: %s. Билетов: %d. Цена: %d руб. Итого: %d руб.",
		name, ticketCount, price, total,
	)
	return receipt, total
}

func isAllowed(age, allowedAge int) bool {
	return age >= allowedAge
}
