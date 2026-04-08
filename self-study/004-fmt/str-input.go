package main

import (
	"fmt"
	"strings"
)

func main() {
	inputString := "user:alice age:30"
	reader := strings.NewReader(inputString)

	var username string
	var age int

	_, err := fmt.Fscanf(reader, "user:%s age:%d", &username, &age)
	if err != nil {
		println(err.Error())
		return
	}
	fmt.Printf("User name : %s\n", username)
	fmt.Printf("User age : %d\n", age)
}
