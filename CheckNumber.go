// Write a function that takes a string as an argument and returns true 
// if the string contains any number, otherwise return false.

package main

import (
	// "fmt"
	"unicode"
)

func CheckNumber(words string) bool {
	for _, char := range words {
		if unicode.IsDigit(rune(char)) {
			return true
		}
	}
	return false 
}
// func main() {
// 	fmt.Println(CheckNumber("Hello"))
// 	fmt.Println(CheckNumber("Hello1"))
// }
