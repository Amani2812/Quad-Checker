package piscine

import "fmt"

func Quada(x, y int) {
	var col = x
	var row = y

	for a := 1; a <= row; a++ {
		for b := 1; b <= col; b++ {
			// top left =========== bottom right ========= bottom left ========= top right
			if a == 1 && b == 1 || a == row && b == col || a == row && b == 1 || a == 1 && b == col {
				fmt.Printf("o")
			} else if b == 1 || b == col { // left wall OR right wall
				fmt.Printf("|")
			} else if a == 1 || a == row { // top OR bottom wall
				fmt.Printf("-")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}
}
