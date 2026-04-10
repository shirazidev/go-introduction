package main

import "fmt"

func main() {
	letters := []string{"a", "b", "c", "d", "e", "f", "g"}

	for index, letter := range letters {
		fmt.Println(index, letter)
	}
}

/*
آرایه → وقتی اندازه دقیقاً مشخص است و می‌خواهید:
         • کنترل کامل روی حافظه داشته باشید
         • داده‌ها کپی شوند (نه اشاره‌گر)
         • برای performance در موارد خاص

اسلایس → تقریباً همیشه!
         • اندازه متغیر → اسلایس
         • ارسال به تابع → اسلایس
         • اضافه/حذف عناصر → اسلایس
*/
