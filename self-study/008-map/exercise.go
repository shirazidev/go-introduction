package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var n int
	fmt.Fscan(in, &n)

	codes := make([]string, n)
	codeToCountry := make(map[string]string)

	for i := 0; i < n; i++ {
		var country, code string
		fmt.Fscan(in, &country, &code)
		codeWithoutPlus := code[1:] // حذف +
		codes[i] = codeWithoutPlus
		codeToCountry[codeWithoutPlus] = country
	}

	var q int
	fmt.Fscan(in, &q)

	for i := 0; i < q; i++ {
		var phone string
		fmt.Fscan(in, &phone)

		found := false
		for _, code := range codes {
			if strings.HasPrefix(phone, "+"+code) {
				fmt.Println(codeToCountry[code])
				found = true
				break
			}
		}
		if !found {
			fmt.Println("Invalid Number")
		}
	}
}
