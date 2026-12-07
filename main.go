package main

import "fmt"

type Notifier interface {
	Send(to, message string) error
}

type Telegram struct{}

func (telegram Telegram) Send(to, message string) error {
	fmt.Println("Send message to " + to + ": " + message)
	return nil
}

type Email struct{}

func (email Email) Send(to, message string) error {
	fmt.Println("Send email to " + to + ": " + message)
	return nil
}

type Sms struct{}

func (sms Sms) Send(to, message string) error {
	fmt.Println("Send SMS to " + to + ": " + message)
	return nil
}

func notify(n Notifier, name string) {
	err := n.Send(name, "Мое большое сообщение на собеседование")
	if err != nil {
		return
	}
}

type Shape interface {
	Area() float64
}

type Rectangle struct {
	width, height float64
}

type Square struct {
	side float64
}

func (sq Square) Area() float64 {
	return sq.side * sq.side
}

func (rect Rectangle) Area() float64 {
	return rect.width * rect.height
}

func calcArea(shape Shape, nameShape string) {
	fmt.Printf("Calculating area for %s with shape %.2f\n", nameShape, shape.Area())
}

func main() {
	notify(Email{}, "Daniil")
	notify(Telegram{}, "Dima")
	notify(Sms{}, "Anna")

	figures := []Shape{Rectangle{10, 10}, Square{5}}
	sumArea := 0.0
	for _, shape := range figures {
		sumArea += shape.Area()
	}
	fmt.Println(sumArea)
}
