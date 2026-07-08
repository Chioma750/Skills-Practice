// write a function that takes a string and a character as arguments and returns the 
// number of times the character appears in the string.

// if the character is not in the string return 0 
// if the string is empty return 0
package main 
import(
	"fmt"
)
func CountChar(input string, text rune) int {
	counter := 0
	for _, char := range input {
		if char == text {
			counter = counter + 1
		}
	}
	return counter
}
func main() {
	fmt.Println(CountChar("Hello World", 'l'))
	fmt.Println(CountChar("5  balloons", 5))
	fmt.Println(CountChar("   ", ' '))
	fmt.Println(CountChar("The 7 deadly sins", '7'))
}