package piscine

import "fmt"

func Quadd(x, y int) {
	var col = x
	var row = y

	for a := 1; a <= row; a++ {
		for b := 1; b <= col; b++ {
			if (a == 1 && b == 1) || (a == row && b == 1) { // top left & top right
				fmt.Printf("A")
			} else if a == row && b == col && (a != 1 && b != 1) || (a == 1 && b == col) { // bottom right & bottom left
				fmt.Printf("C")
				} else if a == row && b == 1 { // bottom left            *********combined bottom left with top left conditions + () )
					fmt.Printf("C")
				} else if a == 1 && b == col { // top right				*********combined bottom right with top right conditions + () )
					fmt.Printf("A")
			} else if b == 1 || b == col { // left wall OR right wall
				fmt.Printf("B")
			} else if a == 1 || a == row { // top OR bottom wall
				fmt.Printf("B")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}
}
