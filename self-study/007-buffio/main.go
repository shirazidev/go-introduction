package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Print("Please enter your name: ")
	reader := bufio.NewReader(os.Stdin)
	fullName, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("error: %s\n", err)
		return
	}
	fullName = strings.TrimSpace(fullName)

	fmt.Printf("Hello %s, welcome here\n", fullName)
}

/*
از bufio.Reader استفاده کنید، زمانی که:

نیاز به کنترل بیشتری روی نحوهٔ خواندن داده‌ها دارید.
می‌خواهید داده‌ها را تا یک جداکنندهٔ دلخواه (غیر از خط جدید) بخوانید.
نیاز به عملیات سطح پایین‌تری مانند Peek (نگاه کردن به بایت‌های بعدی بدون مصرف آن‌ها) یا خواندن تعداد مشخصی بایت دارید.

*/
