package main

import "fmt"

func main() {
	const USDtoEUR = 1.2
	const USDtoRUB = 80.5
	const EURtoRUB = (1 / USDtoEUR) * USDtoRUB
	fmt.Println(EURtoRUB)
}
