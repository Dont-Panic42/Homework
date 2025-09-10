package main

import "fmt"

func main() {
	const USDtoEUR = 1.2
	const USDtoRUB = 80.5
	const EURtoRUB = (1 / USDtoEUR) * USDtoRUB
	fmt.Println(EURtoRUB)
}

func currency() {
	var originalCurrency float64
	fmt.Scan(&originalCurrency)

	var targetCurrency float64
	fmt.Scan(&targetCurrency)
}

func calculation() {
	var quantity float64
	fmt.Scan(&quantity)
	currency()

}
