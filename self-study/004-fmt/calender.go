package main

import (
	"fmt"
	"os"
)

func main() {
	var year, month, day int

	fmt.Printf("Please enter date in YYYY-MM-DD format : ")
	_, err := fmt.Scanf("%d-%d-%d", &year, &month, &day)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Please enter date in YYYY-MM-DD format ")
		return
	}
	fmt.Printf("Date parsed successfully : year=%d month=%d day=%d\n", year, month, day)
}
