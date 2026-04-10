package main

import "fmt"

func main() {
	metals := []string{"gold", "silver"}
	metals = append(metals, "bronze")
	fmt.Println(metals)
	metals = append(metals, "iron", "copper")
	fmt.Println(metals)

}
