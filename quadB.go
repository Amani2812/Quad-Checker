package piscine

import "fmt"

func Quadb(x, y int) {
	var col = x
	var row = y

	for a := 1; a <= row; a++ {
		for b := 1; b <= col; b++ {
			if a == 1 && b == 1 { // top left
				fmt.Printf("/")
			} else if a == row && b == col && (a != 1 && b != 1) { // bottom right 4th program condition
				fmt.Printf("/")
			} else if a == row && b == 1 { // bottom left
				fmt.Printf("\\")
			} else if a == 1 && b == col { // top right
				fmt.Printf("\\")
			} else if b == 1 || b == col { // left wall OR right wall
				fmt.Printf("*")
			} else if a == 1 || a == row { // top OR bottom wall
				fmt.Printf("*")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}
}