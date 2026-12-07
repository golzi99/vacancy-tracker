package main

import (
	"errors"
	"fmt"
)

type Vacation struct {
	Company string
	Grade   string
	Salary  float64
}

func NewVacation(company string, grade string, salary float64) (*Vacation, error) {
	if company == "" || salary == 0 {
		return nil, errors.New("company, salary required")
	}

	return &Vacation{company, grade, salary}, nil
}

func (v Vacation) Info() string {
	return fmt.Sprintf("%s, %s, %.2f рублей", v.Company, v.Grade, v.Salary)
}

func (v *Vacation) RaiseSalary() {
	v.Salary = v.Salary * 1.1
}

func main() {
	vac1, err := NewVacation("Intel", "middle", 350_000.00)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(vac1.Info())
	vac1.RaiseSalary()
	fmt.Println(vac1.Info())
}
