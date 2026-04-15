package main

import "fmt"

func ConvertToDigitalFormat(hour, minute, second int) string {
	return fmt.Sprintf("%02d:%02d:%02d", hour, minute, second)
}

func ExtractTimeUnits(seconds int) (hour, minute, second int) {
	hour = seconds / 3600
	minute = (seconds % 3600) / 60
	second = seconds % 60
	return
}
