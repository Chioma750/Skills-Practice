// Write a function CountAlpha() that takes a string as an argument
// and returns the number of alphabetic characters in the string.
package main

import (
	"fmt"
	"unicode"
)

func CountAlpha(text string) int {
	Counter := 0
	for _, char := range text {
		if unicode.IsLetter(char) {
			Counter = Counter + 1

		}
	}
	return Counter
}
// func main() {
// 	fmt.Println(CountAlpha("Hello world"))
// 	fmt.Println(CountAlpha("H e l l o"))
// 	fmt.Println(CountAlpha("H1e2l3l4o"))
// }
