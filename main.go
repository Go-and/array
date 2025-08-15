package main

import (
	"fmt"
	"math"
)


func main() {
	// var names [3]string
	// names[0] = "Jordan"
	// names[2] = "Kate"
	// names[1] = "Emma"
	// fmt.Println(names)

    // names := [3]string{"John", "Jordan", "Kate"}
	// fmt.Println(names)

	// names := [3]string{"John", "Jordan", "Kate"}
	// fmt.Println(names, len(names))
	// for i := 0; i < len(names); i++ {
	// 	fmt.Println(names[i])
	// }

	marks := [5]float64{11, 10, 12, 8, 11}
	var sum float64 = 0
	for i := 0; i < len(marks); i++ {
		sum += marks[i]
	}
	var result float64 = sum / float64(len(marks))
	fmt.Println(math.Round(result))

}