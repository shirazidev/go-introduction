package main

import "fmt"

func main() {
	playerJerseys := map[string]int{
		"Messi":   10,
		"Ronaldo": 7,
		"Neymar":  11,
	}
	fmt.Println(playerJerseys)
	playerJerseys["Messi"] = 19
	fmt.Println(playerJerseys)
	playerJerseys["Mehdi"] = 9
	fmt.Println(playerJerseys)

	//  how to identify a 0 value or a value on 404
	messiJersey, ok := playerJerseys["Messi"]
	fmt.Printf("%v is the jerssey of messi\n", messiJersey)
	fmt.Printf("Value: %d, Present: %t\n", messiJersey, ok)
	rezaJerssey, ok := playerJerseys["Reza"]
	fmt.Printf("%v is the jerssey of reza\n", rezaJerssey)
	fmt.Printf("Value: %d, Present: %t\n", rezaJerssey, ok)

	// deleting a object from map
	delete(playerJerseys, "Messi")
	fmt.Println(playerJerseys, "\n")

	//	Iterating a map
	for name, jersey := range playerJerseys {
		fmt.Printf("%v is the jerssey of %s\n", jersey, name)
	}
}
