// Write a function that takes a string as an argument and returns the letter G 
// followed by a newline \n if the argument length is more or equal than 3, 
// otherwise returns Invalid Input followed by a newline \n.

// If it's an empty string return G followed by a newline \n.

package main 
import(
	"fmt"
)
func PrintIf(text string) string {
	if text == "" || len(text) >= 3 {
		return "G\n"
	} else {
		return "Invalid Input\n"
	}
}
func main() {
	fmt.Print(PrintIf("abcdefz"))
	fmt.Print(PrintIf("abc"))
	fmt.Print(PrintIf(""))
	fmt.Print(PrintIf("14"))
}