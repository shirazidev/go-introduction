package main

import "fmt"

func main() {
	weekday := [7]string{"Saturday", "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}
	for i := 0; i < len(weekday); i++ {
		fmt.Println(weekday[i])
	}
}
