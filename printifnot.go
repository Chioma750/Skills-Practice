// Write a function that takes a string and returns:
// "G\n" if the string's length is less than 3 (including empty string).
// "Invalid Input\n" otherwise.

package main 
import(
	"fmt"
)
func PrintNot(words string) string {
	if words == "" || len(words) < 3 {
		return "G\n"
	} else {
		return "Invalid Input\n"
	}
}

func main() {
	fmt.Print(PrintNot("abcdefz"))
	fmt.Print(PrintNot("abc"))
	fmt.Print(PrintNot(""))
	fmt.Print(PrintNot("14"))
}