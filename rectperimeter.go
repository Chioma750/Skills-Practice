// Write a function that takes two int's as arguments, representing the length of width 
// and height of a rectangle and returning the perimeter of the rectangle.
// If one of the arguments is negative it should return -1.

package main 
import(
    "fmt"
)
func RectPerimeter(width int, height int) int {
    if width < 0 || height < 0 {
        return -1
    }

    Perimeter := 0 
    
    if width >= 0 || height >= 0 {
        Perimeter = width + width + height + height
    }
    return Perimeter
}

func main() {
	fmt.Println(RectPerimeter(10, 2))
	fmt.Println(RectPerimeter(434343, 898989))
	fmt.Println(RectPerimeter(10, -2))
}
