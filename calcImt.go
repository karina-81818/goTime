package main

import (
	"fmt"
	"os"
)

func main(){
	var weight, height float64
	

	fmt.Println("Введите ваш вес (кг):")
	if _, err := fmt.Scan(&weight); err != nil {
		fmt.Println("Ошибка ввода")
		os.Exit(1)
	}

	fmt.Println("Введите ваш рост (см)):")
	if _, err := fmt.Scan(&height); err != nil {
		fmt.Println("Ошибка ввода")
		os.Exit(1)
	}

	var imt  float64 = (weight/(height*height)*100)*100
	fmt.Printf("Ваш ИМТ: %.2f\n", imt)

	switch{
		case imt < 18:
		fmt.Println("Категория: Недостаточный вес")
		case imt >= 18 && imt < 25:
		fmt.Println("Категория: Нормальный вес")
		case imt >= 25 && imt < 30:
		fmt.Println("Категория: Избыточный вес")
		default:
		fmt.Println("Категория: Ожирение")
	}

}
