package demo

import (
	"fmt"
	"go-findr/algorithms"
)

func main() {
	fmt.Println(algorithms.Distance("gato", "gato"))       // 0
	fmt.Println(algorithms.Distance("gato", "casa"))       // 3
	fmt.Println(algorithms.Distance("karolin", "kathrin")) // 3
	fmt.Println(algorithms.Distance("kitten", "sitting"))  // 3
	fmt.Println(algorithms.Distance("abc", "abcd"))        // 1
}
