package main

import "fmt"

func main() {
	const USDtoEUR = 1.2
	const USDtoRUB = 80.5
	const EURtoRUB = (1 / USDtoEUR) * USDtoRUB
	fmt.Println(EURtoRUB)
}

func currency() (float64, string, string) {
	var quantity float64
	fmt.Print("Введите сумму: ")
	fmt.Scan(&quantity)

	var from string
	fmt.Print("Введите исходную валюту: ")
	fmt.Scan(&from)

	var to string
	fmt.Print("Введите целевую валюту: ")
	fmt.Scan(&to)
	return quantity, from, to
}

func calculation(quantity float64, from string, to string) {

}
