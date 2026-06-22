package main

import "fmt"

func main() {

	// sub 1

	age := 20
	fmt.Println(age)

	age += 1

	fmt.Println(age)

	
	//sub 2

	height := 180
	fmt.Println(height)

	heightInMeters := 1.8

	fmt.Println(heightInMeters)

	// sub 3

	isStudent := true

	fmt.Println(isStudent)

	// sub 4

	temperature := -2

	fmt.Println(temperature)

	fmt.Printf("Погода холодная %d", temperature)

	// sub 5

	favoriteQuote := "Никогда не отправляйтесь в путешествие с теми, кого не любите"

	fmt.Println(favoriteQuote)

	// sub 6

	//float64
	pi := 3.14
	fmt.Println(pi)
	//string
	pi = "3.1415"

	//Это не сработает потому что pi обьявлена как число
}
