package piscine

import (
	"fmt"
	"os"
	"sort"
	"strconv"
)

type Quad struct {
	Name       string
	DimensionX int
	DimensionY int
	Pattern    func(int, int) // Function to generate quad pattern
}

func isQuad(x1, y1, x2, y2, x3, y3, x4, y4 int) bool {
	// Check if all sides are equal
	side1 := (x2-x1)*(x2-x1) + (y2-y1)*(y2-y1)
	side2 := (x3-x2)*(x3-x2) + (y3-y2)*(y3-y2)
	side3 := (x4-x3)*(x4-x3) + (y4-y3)*(y4-y3)
	side4 := (x1-x4)*(x1-x4) + (y1-y4)*(y1-y4)

	if side1 == side2 && side2 == side3 && side3 == side4 {
		// Check if opposite sides are equal
		diag1 := (x3-x1)*(x3-x1) + (y3-y1)*(y3-y1)
		diag2 := (x4-x2)*(x4-x2) + (y4-y2)*(y4-y2)

		if diag1 == diag2 {
			return true
		}
	}
	return false
}

// Function to generate pattern for QuadE
func quadEPattern(x, y int) {
	var i, j, row, col int
	col = x
	row = y
	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {
			if i == 0 && j == 0 {
				// top left
				fmt.Print("A")
			} else if (j == col-1 && j != 0) && (i == row-1 && i != 0) {
				// bottom right
				fmt.Print("A")
			} else if i == row-1 && j == 0 {
				// bottom left
				fmt.Print("C")
			} else if i == 0 && j == col-1 {
				// top right
				fmt.Print("C")
			} else if i == 0 || i == row-1 {
				// top and bottom walls
				fmt.Print("B")
			} else if j == 0 || j == col-1 {
				// left & right walls
				fmt.Print("B")
			} else {
				// inside of square
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

// Function to generate pattern for Quada
func quadaPattern(x, y int) {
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

// Function to generate pattern for Quadb
func quadbPattern(x, y int) {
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

// Function to generate pattern for Quadc
func quadcPattern(x, y int) {
	var col = x
	var row = y
	for a := 1; a <= row; a++ {
		for b := 1; b <= col; b++ {
			if (a == 1 && b == 1) || (a == row && b == 1) { // top left & top right
				fmt.Printf("A")
			} else if a == row && b == col && (a != 1 && b != 1) || (a == 1 && b == col) { // bottom right & bottom left
				fmt.Printf("C")
			} else if a == row && b == 1 { // bottom left
				fmt.Printf("C")
			} else if a == 1 && b == col { // top right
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

// Function to generate pattern for Quadd
func quaddPattern(x, y int) {
	var col = x
	var row = y
	for a := 1; a <= row; a++ {
		for b := 1; b <= col; b++ {
			if (a == 1 && b == 1) || (a == row && b == 1) { // top left & top right
				fmt.Printf("A")
			} else if a == row && b == col && (a != 1 && b != 1) || (a == 1 && b == col) { // bottom right & bottom left
				fmt.Printf("C")
			} else if a == row && b == 1 { // bottom left
				fmt.Printf("C")
			} else if a == 1 && b == col { // top right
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

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: quadchecker <quad>")
		os.Exit(1)
	}

	quadName := os.Args[1]

	// Define the quads with their corresponding patterns
	quads := []Quad{
		{"quadA", 0, 0, quadaPattern}, // Include Quada with its pattern function
		{"quadB", 0, 0, quadbPattern}, // Include Quadb with its pattern function
		{"quadC", 0, 0, quadcPattern}, // Include Quadc with its pattern function
		{"quadD", 0, 0, quaddPattern}, // Include Quadd with its pattern function
		{"quadE", 0, 0, quadEPattern}, // Include quadE with its pattern function
	}

	// Get dimensions from command line arguments
	dimensions := make([]int, len(os.Args)-2)
	for i := 0; i < len(dimensions); i++ {
		val, err := strconv.Atoi(os.Args[i+2])
		if err != nil {
			fmt.Println("Not a quad function")
			os.Exit(1)
		}
		dimensions[i] = val
	}

	// Check if the input dimensions match any quad
	matchingQuads := []string{}
	for _, quad := range quads {
		if isQuad(dimensions[0], dimensions[1], dimensions[2], dimensions[3], dimensions[4], dimensions[5], dimensions[6], dimensions[7]) && quad.Name == quadName {
			matchingQuads = append(matchingQuads, quad.Name)
			if quad.Pattern != nil {
				quad.Pattern(dimensions[0], dimensions[1]) // Call the pattern function if it's not nil
			}
		}
	}

	// Output the result
	if len(matchingQuads) == 0 {
		fmt.Println("Not a quad function")
	} else {
		sort.Strings(matchingQuads) // Sort the matching quads alphabetically
		for i, name := range matchingQuads {
			if i > 0 {
				fmt.Print(" || ")
			}
			fmt.Print(name)
		}
		fmt.Println()
	}
}
