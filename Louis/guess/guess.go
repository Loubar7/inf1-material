package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	secret := rand.IntN(101) - 50

	for range 3 {
		var input int
		for {
			fmt.Print("Gib eine Zahl zwischen -50 und 50 ein:")
			fmt.Scanln(&input)

			if input > 50 || input < -50 {
				fmt.Println("Das war keine zulässige Eingabe")
			} else {
				break
			}
		}

		if input == secret {
			fmt.Println("Super.")
			return
		} else {
			fmt.Println("falsch.")
		}
		fmt.Printf("die richtige Zahl ist %d\n", secret)
	}
}
